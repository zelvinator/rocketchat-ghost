package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("ROCKETCHAT_URL", "")
	t.Setenv("ROCKETCHAT_USER_ID", "")
	t.Setenv("ROCKETCHAT_AUTH_TOKEN", "")
	t.Setenv("ROCKETCHAT_MAX_CONCURRENCY", "")
	t.Setenv("ROCKETCHAT_RETRY_BUDGET", "")
	t.Setenv("ROCKETCHAT_MAX_ATTEMPTS", "")
	t.Setenv("ROCKETCHAT_CACHE_TTL", "")
	t.Setenv("ROCKETCHAT_LIVE_TTL", "")
	t.Setenv("ROCKETCHAT_CACHE_MAX_BYTES", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.RocketChatURL != "http://localhost:3000" {
		t.Errorf("RocketChatURL = %q", cfg.RocketChatURL)
	}
	if cfg.UserID != "" || cfg.AuthToken != "" {
		t.Errorf("credentials = %q/%q, want empty", cfg.UserID, cfg.AuthToken)
	}
	if cfg.MaxConcurrency != 4 {
		t.Errorf("MaxConcurrency = %d, want 4", cfg.MaxConcurrency)
	}
	if cfg.RetryBudget != time.Minute {
		t.Errorf("RetryBudget = %s, want 1m", cfg.RetryBudget)
	}
	if cfg.MaxAttempts != 5 {
		t.Errorf("MaxAttempts = %d, want 5", cfg.MaxAttempts)
	}
	if cfg.CacheTTL != 5*time.Minute {
		t.Errorf("CacheTTL = %s, want 5m", cfg.CacheTTL)
	}
	if cfg.LiveTTL != 15*time.Second {
		t.Errorf("LiveTTL = %s, want 15s", cfg.LiveTTL)
	}
	if cfg.CacheMaxBytes != ByteSize(64<<20) {
		t.Errorf("CacheMaxBytes = %d, want %d", cfg.CacheMaxBytes, ByteSize(64<<20))
	}
}

func TestLoadTuning(t *testing.T) {
	t.Setenv("ROCKETCHAT_MAX_CONCURRENCY", "8")
	t.Setenv("ROCKETCHAT_RETRY_BUDGET", "90s")
	t.Setenv("ROCKETCHAT_MAX_ATTEMPTS", "3")
	t.Setenv("ROCKETCHAT_CACHE_TTL", "0")
	t.Setenv("ROCKETCHAT_LIVE_TTL", "5s")
	t.Setenv("ROCKETCHAT_CACHE_MAX_BYTES", "128MiB")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.MaxConcurrency != 8 {
		t.Errorf("MaxConcurrency = %d, want 8", cfg.MaxConcurrency)
	}
	if cfg.RetryBudget != 90*time.Second {
		t.Errorf("RetryBudget = %s, want 90s", cfg.RetryBudget)
	}
	if cfg.MaxAttempts != 3 {
		t.Errorf("MaxAttempts = %d, want 3", cfg.MaxAttempts)
	}
	if cfg.CacheTTL != 0 {
		t.Errorf("CacheTTL = %s, want 0", cfg.CacheTTL)
	}
	if cfg.LiveTTL != 5*time.Second {
		t.Errorf("LiveTTL = %s, want 5s", cfg.LiveTTL)
	}
	if cfg.CacheMaxBytes != ByteSize(128<<20) {
		t.Errorf("CacheMaxBytes = %d, want %d", cfg.CacheMaxBytes, ByteSize(128<<20))
	}
}

func TestLoadRejectsTuning(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "concurrency text", key: "ROCKETCHAT_MAX_CONCURRENCY", value: "many"},
		{name: "concurrency zero", key: "ROCKETCHAT_MAX_CONCURRENCY", value: "0"},
		{name: "concurrency negative", key: "ROCKETCHAT_MAX_CONCURRENCY", value: "-2"},
		{name: "budget text", key: "ROCKETCHAT_RETRY_BUDGET", value: "soon"},
		{name: "budget zero", key: "ROCKETCHAT_RETRY_BUDGET", value: "0s"},
		{name: "attempts zero", key: "ROCKETCHAT_MAX_ATTEMPTS", value: "0"},
		{name: "cache TTL negative", key: "ROCKETCHAT_CACHE_TTL", value: "-1s"},
		{name: "live TTL negative", key: "ROCKETCHAT_LIVE_TTL", value: "-1s"},
		{name: "cache bytes text", key: "ROCKETCHAT_CACHE_MAX_BYTES", value: "lots"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv(test.key, test.value)
			if _, err := Load(); err == nil {
				t.Errorf("Load with %s=%q returned no error", test.key, test.value)
			}
		})
	}
}

func TestLoadRejectsInvalidURL(t *testing.T) {
	for _, rawURL := range []string{"localhost:3000", "ftp://chat.example.com", "http://"} {
		t.Setenv("ROCKETCHAT_URL", rawURL)
		if _, err := Load(); err == nil {
			t.Errorf("Load with ROCKETCHAT_URL=%q returned no error", rawURL)
		}
	}
}

func TestByteSize(t *testing.T) {
	var size ByteSize
	if err := size.UnmarshalText([]byte("64MiB")); err != nil {
		t.Fatalf("UnmarshalText: %v", err)
	}
	if size != ByteSize(64<<20) {
		t.Errorf("size = %d, want %d", size, ByteSize(64<<20))
	}
	if err := size.UnmarshalText([]byte("1GB")); err != nil {
		t.Fatalf("UnmarshalText: %v", err)
	}
	if size != ByteSize(1<<30) {
		t.Errorf("size = %d, want %d", size, ByteSize(1<<30))
	}
	if err := size.UnmarshalText([]byte("lots")); err == nil {
		t.Error("UnmarshalText(\"lots\") returned no error")
	}
}
