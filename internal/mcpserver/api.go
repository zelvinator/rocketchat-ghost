package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"time"
)

const maxResponseBytes = 8 << 20

// rocketAPI calls the Rocket.Chat REST API.
type rocketAPI struct {
	baseURL   string
	userID    string
	authToken string
	client    *http.Client
	cache     *responseCache
	cacheTTL  time.Duration
	liveTTL   time.Duration
	budget    time.Duration
}

// toolContext bounds one tool call. A caller that already set a shorter
// deadline keeps it.
func (a *rocketAPI) toolContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if a.budget <= 0 {
		return ctx, func() {}
	}
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) <= a.budget {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, a.budget)
}

func (a *rocketAPI) get(ctx context.Context, path string, query url.Values, out any) error {
	if a.userID == "" || a.authToken == "" {
		return ErrNoCredentials
	}

	endpoint := strings.TrimRight(a.baseURL, "/") + "/api/v1/" + path
	key := path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
		key += "?" + query.Encode()
	}

	body, err := a.body(ctx, path, key, endpoint, query, out)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("rocketchat: decode %s response: %w", path, err)
	}
	return nil
}

func (a *rocketAPI) body(ctx context.Context, path, key, endpoint string, query url.Values, out any) ([]byte, error) {
	ttl := a.ttlFor(path, query)
	if a.cache == nil || ttl <= 0 {
		return a.fetch(ctx, path, endpoint)
	}

	return a.cache.getOrLoad(ctx, key, ttl, func(loadCtx context.Context) ([]byte, error) {
		raw, err := a.fetch(loadCtx, path, endpoint)
		if err != nil {
			return nil, err
		}
		trimmed, err := trimJSON(raw, out)
		if err != nil {
			return nil, fmt.Errorf("rocketchat: decode %s response: %w", path, err)
		}
		return trimmed, nil
	})
}

// ttlFor selects the cache lifetime for a path. A zero lifetime means the
// response is not cached.
func (a *rocketAPI) ttlFor(path string, query url.Values) time.Duration {
	switch path {
	case "me":
		return 0
	case "rooms.info", "channels.list", "groups.list", "im.list":
		return a.cacheTTL
	case "channels.history", "groups.history", "im.history":
		// A latest bound closes the window. Without one the page can grow.
		if query.Get("latest") != "" {
			return a.cacheTTL
		}
		return a.liveTTL
	case "chat.search":
		return a.liveTTL
	default:
		return 0
	}
}

func (a *rocketAPI) fetch(ctx context.Context, path, endpoint string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("rocketchat: create %s request: %w", path, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-User-Id", a.userID)
	req.Header.Set("X-Auth-Token", a.authToken)

	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("rocketchat: read %s response: %w", path, err)
	}
	if len(body) > maxResponseBytes {
		return nil, fmt.Errorf("rocketchat: %s response exceeds %d bytes", path, maxResponseBytes)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, newAPIError(resp.StatusCode, body)
	}
	return body, nil
}

// trimJSON drops the fields that the target struct does not model, so the
// cache does not hold data that no tool returns.
func trimJSON(raw []byte, out any) ([]byte, error) {
	if out == nil {
		return raw, nil
	}
	value := reflect.ValueOf(out)
	if value.Kind() != reflect.Pointer || value.IsNil() {
		return raw, nil
	}

	scratch := reflect.New(value.Type().Elem()).Interface()
	if err := json.Unmarshal(raw, scratch); err != nil {
		return nil, err
	}
	return json.Marshal(scratch)
}

type meResponse struct {
	ID       string `json:"_id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Status   string `json:"status"`
	Success  bool   `json:"success"`
}

func (a *rocketAPI) me(ctx context.Context) (*meResponse, error) {
	var out meResponse
	if err := a.get(ctx, "me", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type apiError struct {
	StatusCode int
	Message    string
}

func (e *apiError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("rocketchat: HTTP %d", e.StatusCode)
	}
	return fmt.Sprintf("rocketchat: HTTP %d: %s", e.StatusCode, e.Message)
}

func newAPIError(statusCode int, body []byte) error {
	message := strings.TrimSpace(string(body))
	var payload struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &payload) == nil && payload.Error != "" {
		message = payload.Error
	}
	if len(message) > 512 {
		message = message[:512] + "..."
	}

	return &apiError{
		StatusCode: statusCode,
		Message:    message,
	}
}
