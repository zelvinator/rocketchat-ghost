package mcpserver

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestGateRetriesRateLimit(t *testing.T) {
	var attempts atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if attempts.Add(1) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	client := &http.Client{Transport: newTestGate(http.DefaultTransport)}
	resp, err := client.Get(server.URL)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
	if attempts.Load() != 2 {
		t.Errorf("attempts = %d, want 2", attempts.Load())
	}
}

func TestGateReturnsRateLimitError(t *testing.T) {
	var attempts atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(server.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatalf("NewRequestWithContext: %v", err)
	}
	client := &http.Client{Transport: newTestGate(http.DefaultTransport)}
	_, err = client.Do(req)

	var rateErr *RateLimitError
	if !errors.As(err, &rateErr) {
		t.Fatalf("error = %v, want RateLimitError", err)
	}
	if rateErr.RetryAfter <= 0 {
		t.Errorf("RetryAfter = %s, want a positive wait", rateErr.RetryAfter)
	}
	if attempts.Load() != 1 {
		t.Errorf("attempts = %d, want 1", attempts.Load())
	}
}

func TestGateStopsOnCanceledContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "1")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(server.Close)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatalf("NewRequestWithContext: %v", err)
	}

	client := &http.Client{Transport: newTestGate(http.DefaultTransport)}
	_, err = client.Do(req)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestGateCapsConcurrency(t *testing.T) {
	const limit = 2
	const requests = 8

	var inFlight atomic.Int32
	var peak atomic.Int32

	base := roundTripFunc(func(*http.Request) (*http.Response, error) {
		current := inFlight.Add(1)
		for {
			old := peak.Load()
			if current <= old || peak.CompareAndSwap(old, current) {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
		inFlight.Add(-1)
		return okResponse(), nil
	})

	gate := newTestGate(base)
	gate.slots = make(chan struct{}, limit)
	client := &http.Client{Transport: gate}

	done := make(chan struct{})
	for range requests {
		go func() {
			defer func() { done <- struct{}{} }()
			resp, err := client.Get("http://example.test")
			if err == nil {
				resp.Body.Close()
			}
		}()
	}
	for range requests {
		<-done
	}

	if peak.Load() > limit {
		t.Errorf("peak concurrency = %d, want at most %d", peak.Load(), limit)
	}
}

func TestGateSharesRateLimitWindow(t *testing.T) {
	var firstLimit atomic.Int64
	var secondRequest atomic.Int64
	var firstRetried atomic.Bool

	base := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Path {
		case "/first":
			if firstRetried.CompareAndSwap(false, true) {
				firstLimit.Store(time.Now().UnixNano())
				return rateLimitResponse("1"), nil
			}
			return okResponse(), nil
		case "/second":
			secondRequest.Store(time.Now().UnixNano())
			return okResponse(), nil
		}
		return okResponse(), nil
	})

	gate := newTestGate(base)
	client := &http.Client{Transport: gate}

	firstDone := make(chan struct{})
	go func() {
		defer close(firstDone)
		resp, err := client.Get("http://example.test/first")
		if err == nil {
			resp.Body.Close()
		}
	}()

	deadline := time.Now().Add(2 * time.Second)
	for firstLimit.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	if firstLimit.Load() == 0 {
		t.Fatal("first request did not hit the rate limit")
	}

	resp, err := client.Get("http://example.test/second")
	if err != nil {
		t.Fatalf("second Get: %v", err)
	}
	resp.Body.Close()
	<-firstDone

	waited := time.Duration(secondRequest.Load() - firstLimit.Load())
	if waited < 900*time.Millisecond {
		t.Errorf("second request waited %s, want at least 900ms", waited)
	}
}

func TestGateStopsAtAttemptCap(t *testing.T) {
	var attempts atomic.Int32

	base := roundTripFunc(func(*http.Request) (*http.Response, error) {
		attempts.Add(1)
		return rateLimitResponse("0"), nil
	})

	gate := newTestGate(base)
	gate.maxAttempts = 3
	client := &http.Client{Transport: gate}

	resp, err := client.Get("http://example.test")
	if resp != nil {
		resp.Body.Close()
	}

	var rateErr *RateLimitError
	if !errors.As(err, &rateErr) {
		t.Fatalf("error = %v, want RateLimitError", err)
	}
	if attempts.Load() != 3 {
		t.Errorf("attempts = %d, want 3", attempts.Load())
	}
}

func TestGateRetriesServerErrors(t *testing.T) {
	var attempts atomic.Int32

	base := roundTripFunc(func(*http.Request) (*http.Response, error) {
		if attempts.Add(1) == 1 {
			return &http.Response{
				StatusCode: http.StatusServiceUnavailable,
				Header:     http.Header{},
				Body:       io.NopCloser(strings.NewReader("unavailable")),
			}, nil
		}
		return okResponse(), nil
	})

	client := &http.Client{Transport: newTestGate(base)}
	resp, err := client.Get("http://example.test")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
	if attempts.Load() != 2 {
		t.Errorf("attempts = %d, want 2", attempts.Load())
	}
}

func TestGateReturnsLastServerError(t *testing.T) {
	var attempts atomic.Int32

	base := roundTripFunc(func(*http.Request) (*http.Response, error) {
		attempts.Add(1)
		return &http.Response{
			StatusCode: http.StatusBadGateway,
			Header:     http.Header{},
			Body:       io.NopCloser(strings.NewReader("bad gateway")),
		}, nil
	})

	gate := newTestGate(base)
	gate.maxAttempts = 2
	client := &http.Client{Transport: gate}

	resp, err := client.Get("http://example.test")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadGateway {
		t.Errorf("status = %d, want 502", resp.StatusCode)
	}
	if attempts.Load() != 2 {
		t.Errorf("attempts = %d, want 2", attempts.Load())
	}
}

func TestGateDoesNotRetryClientErrors(t *testing.T) {
	var attempts atomic.Int32

	base := roundTripFunc(func(*http.Request) (*http.Response, error) {
		attempts.Add(1)
		return &http.Response{
			StatusCode: http.StatusBadRequest,
			Header:     http.Header{},
			Body:       io.NopCloser(strings.NewReader("bad request")),
		}, nil
	})

	client := &http.Client{Transport: newTestGate(base)}
	resp, err := client.Get("http://example.test")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
	if attempts.Load() != 1 {
		t.Errorf("attempts = %d, want 1", attempts.Load())
	}
}

func TestGateRetryDelayHeaderForms(t *testing.T) {
	gate := newTestGate(http.DefaultTransport)

	delayFor := func(value string) time.Duration {
		resp := &http.Response{Header: http.Header{}}
		resp.Header.Set("Retry-After", value)
		return retryDelay(resp, 0, gate)
	}

	if got := delayFor("2"); got != 2*time.Second {
		t.Errorf("seconds = %s, want 2s", got)
	}
	if got := delayFor("0"); got != gate.minGap {
		t.Errorf("zero = %s, want the %s floor", got, gate.minGap)
	}
	if got := delayFor("-5"); got != gate.minGap {
		t.Errorf("negative = %s, want the %s floor", got, gate.minGap)
	}
	if got := delayFor("soon"); got < gate.minGap || got > gate.minGap+gate.jitter {
		t.Errorf("garbage = %s, want the backoff range", got)
	}
	if got := delayFor(time.Now().Add(-time.Hour).UTC().Format(http.TimeFormat)); got != gate.minGap {
		t.Errorf("past date = %s, want the %s floor", got, gate.minGap)
	}
	if got := delayFor(time.Now().Add(30 * time.Second).UTC().Format(http.TimeFormat)); got < 28*time.Second || got > 31*time.Second {
		t.Errorf("future date = %s, want about 30s", got)
	}
}

func TestGateWindowClampsToBudget(t *testing.T) {
	gate := newTestGate(http.DefaultTransport)
	gate.maxWindow = 100 * time.Millisecond

	gate.extendWindow(time.Hour)

	wait := time.Until(time.Unix(0, gate.next.Load()))
	if wait > 150*time.Millisecond {
		t.Errorf("window = %s, want at most the 100ms budget", wait)
	}
	if wait <= 0 {
		t.Errorf("window = %s, want a positive wait", wait)
	}
}

func TestGateBackoffGrowsAndCaps(t *testing.T) {
	gate := newTestGate(http.DefaultTransport)
	gate.baseDelay = 10 * time.Millisecond
	gate.maxDelay = 25 * time.Millisecond
	gate.minGap = time.Millisecond
	gate.jitter = 0

	if got := gate.backoff(0); got != 10*time.Millisecond {
		t.Errorf("backoff(0) = %s, want 10ms", got)
	}
	if got := gate.backoff(1); got != 20*time.Millisecond {
		t.Errorf("backoff(1) = %s, want 20ms", got)
	}
	if got := gate.backoff(5); got != 25*time.Millisecond {
		t.Errorf("backoff(5) = %s, want the 25ms cap", got)
	}
}

func TestGateRefusesNonReplayableBody(t *testing.T) {
	var attempts atomic.Int32

	base := roundTripFunc(func(*http.Request) (*http.Response, error) {
		attempts.Add(1)
		return rateLimitResponse("0"), nil
	})

	client := &http.Client{Transport: newTestGate(base)}
	req, err := http.NewRequest(http.MethodPost, "http://example.test", io.NopCloser(strings.NewReader("payload")))
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}

	_, err = client.Do(req)
	if err == nil || !strings.Contains(err.Error(), "not replayable") {
		t.Fatalf("error = %v, want a non-replayable body error", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func newTestGate(base http.RoundTripper) *gateTransport {
	return &gateTransport{
		base:        base,
		slots:       make(chan struct{}, 4),
		maxAttempts: 5,
		baseDelay:   time.Millisecond,
		maxDelay:    10 * time.Millisecond,
		minGap:      time.Millisecond,
		maxWindow:   time.Second,
	}
}

func okResponse() *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader("ok")),
	}
}

func rateLimitResponse(retryAfter string) *http.Response {
	header := http.Header{}
	header.Set("Retry-After", retryAfter)
	return &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     header,
		Body:       io.NopCloser(strings.NewReader("rate limited")),
	}
}
