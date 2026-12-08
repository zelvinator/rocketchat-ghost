// Package mcpserver builds the MCP server and registers its tools.
package mcpserver

import (
	"log/slog"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Options configures the MCP server.
type Options struct {
	// RocketChatURL is the base URL of the Rocket.Chat workspace.
	RocketChatURL string
	// UserID is the ID of the user that owns AuthToken.
	UserID string
	// AuthToken is a Rocket.Chat personal access token.
	AuthToken string
	// Version is reported to clients in the server metadata.
	Version string
	// Logger receives server logs. A nil logger discards them.
	Logger *slog.Logger

	// MaxConcurrency limits in-flight Rocket.Chat requests. Zero uses the
	// default of 4.
	MaxConcurrency int
	// RetryBudget bounds one tool call. Zero uses the default of 60s.
	RetryBudget time.Duration
	// MaxAttempts bounds one HTTP request. Zero uses the default of 5.
	MaxAttempts int
	// CacheTTL is the lifetime of room metadata and closed history pages.
	// Zero disables caching for those responses.
	CacheTTL time.Duration
	// LiveTTL is the lifetime of the newest history page and search results.
	// Zero disables caching for those responses.
	LiveTTL time.Duration
	// CacheMaxBytes bounds the response cache. Zero uses the default of 64MiB.
	CacheMaxBytes int64
}

func (o Options) concurrency() int {
	if o.MaxConcurrency > 0 {
		return o.MaxConcurrency
	}
	return defaultConcurrency
}

func (o Options) retryBudget() time.Duration {
	if o.RetryBudget > 0 {
		return o.RetryBudget
	}
	return defaultRetryBudget
}

func (o Options) attempts() int {
	if o.MaxAttempts > 0 {
		return o.MaxAttempts
	}
	return defaultMaxAttempts
}

func (o Options) cacheBytes() int64 {
	if o.CacheMaxBytes > 0 {
		return o.CacheMaxBytes
	}
	return defaultCacheMaxBytes
}

// New returns an MCP server with all Rocket.Chat tools registered.
func New(opts Options) *mcp.Server {
	if opts.Version == "" {
		opts.Version = "dev"
	}

	cache := newResponseCache(opts.cacheBytes())
	cache.loadTimeout = opts.retryBudget()

	api := &rocketAPI{
		baseURL:   strings.TrimRight(opts.RocketChatURL, "/"),
		userID:    opts.UserID,
		authToken: opts.AuthToken,
		client:    newHTTPClient(opts),
		cache:     cache,
		cacheTTL:  opts.CacheTTL,
		liveTTL:   opts.LiveTTL,
		budget:    opts.retryBudget(),
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "rocketchat-mcp",
		Title:   "Rocket.Chat MCP",
		Version: opts.Version,
	}, &mcp.ServerOptions{
		Instructions: "Tools for a Rocket.Chat workspace. Use rocketchat_list_channels and rocketchat_list_dms to find room IDs, then rocketchat_list_messages to read a room or rocketchat_search_messages to search inside one. Call rocketchat_me to check the configured credentials.",
		Logger:       opts.Logger,
	})

	addTools(server, api, opts.UserID != "" && opts.AuthToken != "")
	return server
}
