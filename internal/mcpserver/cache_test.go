package mcpserver

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCacheServesRepeatedPage(t *testing.T) {
	counter := newRequestCounter()
	url := newFakeRocketChatWithCounter(t, false, counter)
	session := connectWithOptions(t, Options{
		RocketChatURL: url,
		UserID:        "user-1",
		AuthToken:     "token-1",
		CacheTTL:      time.Minute,
		LiveTTL:       time.Minute,
	})

	args := map[string]any{"room_id": "C1", "limit": 3}
	for range 2 {
		result := callTool(t, session, "rocketchat_list_messages", args)
		if result.IsError {
			t.Fatalf("rocketchat_list_messages returned a tool error: %s", textOf(result))
		}
	}

	if got := counter.get("/api/v1/channels.history"); got != 1 {
		t.Errorf("history requests = %d, want 1", got)
	}
	if got := counter.get("/api/v1/rooms.info"); got != 1 {
		t.Errorf("room info requests = %d, want 1", got)
	}
}

func TestCacheLiveTTLExpires(t *testing.T) {
	counter := newRequestCounter()
	url := newFakeRocketChatWithCounter(t, false, counter)
	session := connectWithOptions(t, Options{
		RocketChatURL: url,
		UserID:        "user-1",
		AuthToken:     "token-1",
		CacheTTL:      time.Minute,
		LiveTTL:       20 * time.Millisecond,
	})

	args := map[string]any{"room_id": "C1", "limit": 3}
	callTool(t, session, "rocketchat_list_messages", args)
	time.Sleep(50 * time.Millisecond)
	callTool(t, session, "rocketchat_list_messages", args)

	if got := counter.get("/api/v1/channels.history"); got != 2 {
		t.Errorf("history requests = %d, want 2", got)
	}
	if got := counter.get("/api/v1/rooms.info"); got != 1 {
		t.Errorf("room info requests = %d, want 1", got)
	}
}

func TestCacheClosedPageUsesSlowTTL(t *testing.T) {
	counter := newRequestCounter()
	url := newFakeRocketChatWithCounter(t, false, counter)
	session := connectWithOptions(t, Options{
		RocketChatURL: url,
		UserID:        "user-1",
		AuthToken:     "token-1",
		CacheTTL:      time.Minute,
		LiveTTL:       20 * time.Millisecond,
	})

	args := map[string]any{
		"room_id": "C1",
		"limit":   2,
		"before":  "2026-11-08T14:00:00Z",
	}
	callTool(t, session, "rocketchat_list_messages", args)
	time.Sleep(50 * time.Millisecond)
	callTool(t, session, "rocketchat_list_messages", args)

	if got := counter.get("/api/v1/channels.history"); got != 1 {
		t.Errorf("history requests = %d, want 1", got)
	}
}

func TestCacheDisabledWithZeroTTL(t *testing.T) {
	counter := newRequestCounter()
	url := newFakeRocketChatWithCounter(t, false, counter)
	session := connectWithOptions(t, Options{
		RocketChatURL: url,
		UserID:        "user-1",
		AuthToken:     "token-1",
		CacheTTL:      0,
		LiveTTL:       0,
	})

	args := map[string]any{"room_id": "C1", "limit": 3}
	for range 2 {
		callTool(t, session, "rocketchat_list_messages", args)
	}

	if got := counter.get("/api/v1/channels.history"); got != 2 {
		t.Errorf("history requests = %d, want 2", got)
	}
	if got := counter.get("/api/v1/rooms.info"); got != 2 {
		t.Errorf("room info requests = %d, want 2", got)
	}
}

func TestCacheDoesNotStoreMe(t *testing.T) {
	counter := newRequestCounter()
	url := newFakeRocketChatWithCounter(t, false, counter)
	session := connectWithOptions(t, Options{
		RocketChatURL: url,
		UserID:        "user-1",
		AuthToken:     "token-1",
		CacheTTL:      time.Minute,
		LiveTTL:       time.Minute,
	})

	for range 2 {
		result := callTool(t, session, "rocketchat_me", nil)
		if result.IsError {
			t.Fatalf("rocketchat_me returned a tool error: %s", textOf(result))
		}
	}

	if got := counter.get("/api/v1/me"); got != 2 {
		t.Errorf("me requests = %d, want 2", got)
	}
}

func TestCacheExpires(t *testing.T) {
	cache := newResponseCache(1024)
	cache.set("key", []byte("body"), 20*time.Millisecond)

	if _, ok := cache.get("key"); !ok {
		t.Fatal("fresh entry is missing")
	}

	time.Sleep(40 * time.Millisecond)
	if _, ok := cache.get("key"); ok {
		t.Fatal("expired entry is still present")
	}
}

func TestCacheEvictsByBytes(t *testing.T) {
	cache := newResponseCache(10)
	cache.set("a", make([]byte, 6), time.Minute)
	cache.set("b", make([]byte, 6), time.Minute)

	if _, ok := cache.get("a"); ok {
		t.Error("oldest entry was not evicted")
	}
	if _, ok := cache.get("b"); !ok {
		t.Error("newest entry is missing")
	}
}

func TestCacheDoesNotStoreErrors(t *testing.T) {
	cache := newResponseCache(1024)
	cache.loadTimeout = time.Second

	_, err := cache.getOrLoad(context.Background(), "key", time.Minute, func(context.Context) ([]byte, error) {
		return nil, errors.New("boom")
	})
	if err == nil {
		t.Fatal("getOrLoad returned no error")
	}
	if _, ok := cache.get("key"); ok {
		t.Error("failed load was cached")
	}
}

func TestCacheSingleflight(t *testing.T) {
	cache := newResponseCache(1024)
	cache.loadTimeout = time.Second

	var loads atomic.Int32
	load := func(context.Context) ([]byte, error) {
		loads.Add(1)
		time.Sleep(20 * time.Millisecond)
		return []byte("body"), nil
	}

	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body, err := cache.getOrLoad(context.Background(), "key", time.Minute, load)
			if err != nil {
				t.Errorf("getOrLoad: %v", err)
				return
			}
			if string(body) != "body" {
				t.Errorf("body = %q, want %q", body, "body")
			}
		}()
	}
	wg.Wait()

	if loads.Load() != 1 {
		t.Errorf("loads = %d, want 1", loads.Load())
	}
}

func TestTrimJSONDropsUnmodelledFields(t *testing.T) {
	raw := []byte(`{"messages":[{"_id":"M1","rid":"C1","msg":"hi","ts":"2026-11-08T11:00:00Z","u":{"_id":"u1","username":"alice"},"md":[{"type":"PARAGRAPH"}],"reactions":{}}],"success":true}`)

	var out historyResponse
	trimmed, err := trimJSON(raw, &out)
	if err != nil {
		t.Fatalf("trimJSON: %v", err)
	}

	if !strings.Contains(string(trimmed), "M1") {
		t.Error("trimmed body lost a modelled field")
	}
	for _, dropped := range []string{"md", "reactions"} {
		if strings.Contains(string(trimmed), dropped) {
			t.Errorf("trimmed body still has %q", dropped)
		}
	}
}

func TestTrimJSONWithoutOutputReturnsRaw(t *testing.T) {
	raw := []byte(`{"ok":true}`)
	trimmed, err := trimJSON(raw, nil)
	if err != nil {
		t.Fatalf("trimJSON: %v", err)
	}
	if string(trimmed) != string(raw) {
		t.Errorf("trimmed = %q, want the input", trimmed)
	}
}
