package mcpserver

import (
	"context"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const (
	defaultConcurrency = 4
	defaultMaxAttempts = 5
	defaultRetryBudget = 60 * time.Second

	defaultBackoff    = 500 * time.Millisecond
	defaultMaxBackoff = 5 * time.Second
	defaultMinGap     = 250 * time.Millisecond
	defaultJitter     = 250 * time.Millisecond
)

// RateLimitError reports that Rocket.Chat rate limited a request.
//
// RetryAfter is when this process will consider the next request. It is
// bounded by the retry budget, so it can be shorter than the value that
// Rocket.Chat sent.
type RateLimitError struct {
	RetryAfter time.Duration
}

func (e *RateLimitError) Error() string {
	if e.RetryAfter <= 0 {
		return "rocketchat: rate limit reached"
	}
	return fmt.Sprintf("rocketchat: rate limit reached; retry after %s", e.RetryAfter.Round(time.Millisecond))
}

// gateTransport limits concurrent requests and paces retries.
//
// All requests share one rate-limit window. When one response reports
// Retry-After, every waiting request honors it. The transport retries 429
// responses, retryable 5xx responses, and transport errors until maxAttempts
// or the caller's deadline, whichever comes first.
type gateTransport struct {
	base        http.RoundTripper
	slots       chan struct{}
	next        atomic.Int64 // unix nanoseconds; 0 means no window
	maxAttempts int
	baseDelay   time.Duration
	maxDelay    time.Duration
	minGap      time.Duration
	jitter      time.Duration
	maxWindow   time.Duration
}

func newGateTransport(opts Options, base http.RoundTripper) *gateTransport {
	return &gateTransport{
		base:        base,
		slots:       make(chan struct{}, opts.concurrency()),
		maxAttempts: opts.attempts(),
		baseDelay:   defaultBackoff,
		maxDelay:    defaultMaxBackoff,
		minGap:      defaultMinGap,
		jitter:      defaultJitter,
		maxWindow:   opts.retryBudget(),
	}
}

func (t *gateTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()

	for attempt := 0; attempt < t.maxAttempts; attempt++ {
		if err := t.wait(ctx); err != nil {
			return nil, err
		}

		attemptReq := req
		if attempt > 0 {
			var err error
			attemptReq, err = replayRequest(req)
			if err != nil {
				return nil, err
			}
		}

		if err := t.acquire(ctx); err != nil {
			return nil, err
		}
		resp, err := t.base.RoundTrip(attemptReq)
		t.release()

		if err != nil {
			if ctx.Err() != nil || attempt == t.maxAttempts-1 {
				return nil, err
			}
			if err := sleepContext(ctx, t.backoff(attempt)); err != nil {
				return nil, err
			}
			continue
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			delay := t.capWindow(retryDelay(resp, attempt, t))
			drainAndClose(resp.Body)
			t.extendWindow(delay)
			if attempt == t.maxAttempts-1 {
				return nil, &RateLimitError{RetryAfter: delay}
			}
			continue
		}

		if isRetryableStatus(resp.StatusCode) {
			if attempt == t.maxAttempts-1 {
				return resp, nil
			}
			drainAndClose(resp.Body)
			if err := sleepContext(ctx, t.backoff(attempt)); err != nil {
				return nil, err
			}
			continue
		}

		return resp, nil
	}

	return nil, fmt.Errorf("rocketchat: retry loop ended without a response")
}

// wait blocks until the shared rate-limit window opens.
func (t *gateTransport) wait(ctx context.Context) error {
	nanos := t.next.Load()
	if nanos == 0 {
		return nil
	}

	next := time.Unix(0, nanos)
	delay := time.Until(next)
	if delay <= 0 {
		return nil
	}

	// Do not sleep past the caller's deadline. Report the wait instead so
	// the caller gets a rate-limit error rather than a bare deadline.
	if deadline, ok := ctx.Deadline(); ok && next.After(deadline) {
		return &RateLimitError{RetryAfter: delay}
	}

	if t.jitter > 0 {
		delay += rand.N(t.jitter)
	}
	return sleepContext(ctx, delay)
}

// extendWindow moves the shared window to at least now+delay.
func (t *gateTransport) extendWindow(delay time.Duration) {
	target := time.Now().Add(t.capWindow(delay)).UnixNano()
	for {
		current := t.next.Load()
		if current >= target {
			return
		}
		if t.next.CompareAndSwap(current, target) {
			return
		}
	}
}

// capWindow bounds one wait by the floor and the retry budget.
func (t *gateTransport) capWindow(delay time.Duration) time.Duration {
	if delay < t.minGap {
		delay = t.minGap
	}
	if t.maxWindow > 0 && delay > t.maxWindow {
		delay = t.maxWindow
	}
	return delay
}

func (t *gateTransport) backoff(attempt int) time.Duration {
	delay := t.baseDelay << attempt
	if delay <= 0 || delay > t.maxDelay {
		delay = t.maxDelay
	}
	if delay < t.minGap {
		delay = t.minGap
	}
	if t.jitter > 0 {
		delay += rand.N(t.jitter)
	}
	return delay
}

func (t *gateTransport) acquire(ctx context.Context) error {
	if t.slots == nil {
		return nil
	}
	select {
	case t.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (t *gateTransport) release() {
	if t.slots == nil {
		return
	}
	<-t.slots
}

func retryDelay(resp *http.Response, attempt int, t *gateTransport) time.Duration {
	value := strings.TrimSpace(resp.Header.Get("Retry-After"))
	if value != "" {
		if seconds, err := strconv.Atoi(value); err == nil {
			if seconds <= 0 {
				return t.minGap
			}
			return time.Duration(seconds) * time.Second
		}
		if when, err := http.ParseTime(value); err == nil {
			delay := time.Until(when)
			if delay <= 0 {
				return t.minGap
			}
			return delay
		}
	}
	return t.backoff(attempt)
}

func isRetryableStatus(code int) bool {
	return code == http.StatusInternalServerError || code == http.StatusBadGateway ||
		code == http.StatusServiceUnavailable || code == http.StatusGatewayTimeout
}

func replayRequest(req *http.Request) (*http.Request, error) {
	clone := req.Clone(req.Context())
	if req.Body == nil {
		return clone, nil
	}
	if req.GetBody == nil {
		return nil, fmt.Errorf("rocketchat: cannot retry %s %s: request body is not replayable", req.Method, req.URL)
	}

	body, err := req.GetBody()
	if err != nil {
		return nil, fmt.Errorf("rocketchat: recreate %s %s body: %w", req.Method, req.URL, err)
	}
	clone.Body = body
	return clone, nil
}

func sleepContext(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return nil
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func drainAndClose(body io.ReadCloser) {
	if body == nil {
		return
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(body, 4<<10))
	_ = body.Close()
}
func newHTTPClient(opts Options) *http.Client {
	base := http.DefaultTransport.(*http.Transport).Clone()
	base.MaxIdleConnsPerHost = opts.concurrency()

	return &http.Client{
		Transport: newGateTransport(opts, base),
	}
}
