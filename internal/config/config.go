// Package config reads server configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	units "github.com/docker/go-units"
)

// Config holds the runtime settings of the server.
type Config struct {
	// RocketChatURL is the base URL of the Rocket.Chat workspace.
	RocketChatURL string `env:"ROCKETCHAT_URL" envDefault:"http://localhost:3000"`
	// UserID is the ID of the user that owns AuthToken.
	UserID string `env:"ROCKETCHAT_USER_ID"`
	// AuthToken is a Rocket.Chat personal access token.
	AuthToken string `env:"ROCKETCHAT_AUTH_TOKEN"`
	// MaxConcurrency limits in-flight Rocket.Chat requests.
	MaxConcurrency int `env:"ROCKETCHAT_MAX_CONCURRENCY" envDefault:"4"`
	// RetryBudget bounds one tool call.
	RetryBudget time.Duration `env:"ROCKETCHAT_RETRY_BUDGET" envDefault:"60s"`
	// MaxAttempts bounds one HTTP request.
	MaxAttempts int `env:"ROCKETCHAT_MAX_ATTEMPTS" envDefault:"5"`
	// CacheTTL is the lifetime of room metadata and closed history pages.
	// Zero disables caching for those responses.
	CacheTTL time.Duration `env:"ROCKETCHAT_CACHE_TTL" envDefault:"300s"`
	// LiveTTL is the lifetime of the newest history page and search results.
	// Zero disables caching for those responses.
	LiveTTL time.Duration `env:"ROCKETCHAT_LIVE_TTL" envDefault:"15s"`
	// CacheMaxBytes bounds the response cache.
	CacheMaxBytes ByteSize `env:"ROCKETCHAT_CACHE_MAX_BYTES" envDefault:"64MiB"`
}

// ByteSize is a byte count that accepts a unit suffix such as MiB.
type ByteSize int64

func (b *ByteSize) UnmarshalText(text []byte) error {
	value, err := units.RAMInBytes(string(text))
	if err != nil {
		return err
	}
	*b = ByteSize(value)
	return nil
}

// Load reads configuration from the environment.
//
// The server starts without credentials. Tools that call Rocket.Chat then
// return an error until ROCKETCHAT_USER_ID and ROCKETCHAT_AUTH_TOKEN are set.
func Load() (Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, err
	}
	cfg.RocketChatURL = strings.TrimRight(cfg.RocketChatURL, "/")

	u, err := url.Parse(cfg.RocketChatURL)
	if err != nil {
		return Config{}, fmt.Errorf("ROCKETCHAT_URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return Config{}, fmt.Errorf("ROCKETCHAT_URL: unsupported scheme %q: use http or https", u.Scheme)
	}
	if u.Host == "" {
		return Config{}, fmt.Errorf("ROCKETCHAT_URL: missing host in %q", cfg.RocketChatURL)
	}

	checks := []struct {
		ok  bool
		msg string
	}{
		{cfg.MaxConcurrency > 0, "ROCKETCHAT_MAX_CONCURRENCY: must be greater than 0"},
		{cfg.RetryBudget > 0, "ROCKETCHAT_RETRY_BUDGET: must be greater than 0"},
		{cfg.MaxAttempts > 0, "ROCKETCHAT_MAX_ATTEMPTS: must be greater than 0"},
		{cfg.CacheTTL >= 0, "ROCKETCHAT_CACHE_TTL: must not be negative"},
		{cfg.LiveTTL >= 0, "ROCKETCHAT_LIVE_TTL: must not be negative"},
		{cfg.CacheMaxBytes >= 0, "ROCKETCHAT_CACHE_MAX_BYTES: must not be negative"},
	}
	for _, check := range checks {
		if !check.ok {
			return Config{}, errors.New(check.msg)
		}
	}

	return cfg, nil
}
