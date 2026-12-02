package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"forgejo.srv.hnatekmar.dev/hnatekmar/rocketchat-ghost/internal/config"
)

// doctorResult holds the outcome of a single check.
type doctorResult struct {
	Check string
	OK    bool
	Help  string
}

// runDoctor validates the environment and Rocket.Chat connectivity, then
// prints a ready-to-paste MCP client configuration. It exits with status 0
// when every check passes and 1 otherwise.
func runDoctor(cfg config.Config) int {
	results := []doctorResult{}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// --- Check 1: ROCKETCHAT_URL ---
	urlOK := cfg.RocketChatURL != "" && strings.HasPrefix(cfg.RocketChatURL, "http")
	help := ""
	if !urlOK {
		help = "Set ROCKETCHAT_URL to your workspace URL, e.g. https://chat.example.com"
	}
	results = append(results, doctorResult{Check: "ROCKETCHAT_URL", OK: urlOK, Help: help})

	// --- Check 2: credentials ---
	userID := os.Getenv("ROCKETCHAT_USER_ID")
	authToken := os.Getenv("ROCKETCHAT_AUTH_TOKEN")
	credsOK := userID != "" && authToken != ""
	help = ""
	if !credsOK {
		help = "In Rocket.Chat go to My Account > Personal Access Tokens, create a token, and set both ROCKETCHAT_USER_ID and ROCKETCHAT_AUTH_TOKEN"
	}
	results = append(results, doctorResult{Check: "ROCKETCHAT_USER_ID and ROCKETCHAT_AUTH_TOKEN", OK: credsOK, Help: help})

	// --- Check 3: Rocket.Chat API reachability ---
	apiReachable := false
	reachHelp := ""
	if urlOK {
		endpoint := strings.TrimRight(cfg.RocketChatURL, "/") + "/api/v1/info"
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err == nil {
			resp, err := http.DefaultClient.Do(req)
			if err == nil {
				resp.Body.Close()
				apiReachable = resp.StatusCode < 500
			}
		}
	}
	if !apiReachable {
		reachHelp = "Could not reach " + cfg.RocketChatURL + "/api/v1/info — check the URL and your network"
	}
	results = append(results, doctorResult{Check: "Rocket.Chat reachable", OK: apiReachable, Help: reachHelp})

	// --- Check 4: authentication ---
	authOK := false
	authHelp := ""
	if apiReachable && credsOK {
		endpoint := strings.TrimRight(cfg.RocketChatURL, "/") + "/api/v1/users.info?" + url.Values{"userId": {userID}}.Encode()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err == nil {
			req.Header.Set("X-User-Id", userID)
			req.Header.Set("X-Auth-Token", authToken)
			resp, err := http.DefaultClient.Do(req)
			if err == nil {
				body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					var payload struct {
						Success bool `json:"success"`
					}
					if json.Unmarshal(body, &payload) == nil && payload.Success {
						authOK = true
					}
				}
				if !authOK {
					if resp.StatusCode == http.StatusUnauthorized {
						authHelp = "The server rejected the token: check that ROCKETCHAT_USER_ID matches the user ID shown next to the token"
					} else {
						authHelp = fmt.Sprintf("Rocket.Chat returned HTTP %d", resp.StatusCode)
					}
				}
			}
		}
	} else if !credsOK {
		authHelp = "Skipped: credentials are not set"
	} else if !apiReachable {
		authHelp = "Skipped: Rocket.Chat is not reachable"
	}
	results = append(results, doctorResult{Check: "Authentication", OK: authOK, Help: authHelp})

	// --- Print results ---
	fmt.Println("rocketchat-ghost doctor")
	fmt.Println()
	passed := 0
	for _, r := range results {
		icon := "✗"
		if r.OK {
			icon = "✓"
			passed++
		}
		fmt.Printf("  %s %s\n", icon, r.Check)
		if !r.OK && r.Help != "" {
			fmt.Printf("    %s\n", r.Help)
		}
	}
	fmt.Println()

	if passed == len(results) {
		fmt.Println("All checks passed. Paste this into your MCP client config:")
		fmt.Println()
		printClientConfig(cfg, userID, authToken)
		return 0
	}

	fmt.Printf("%d of %d checks passed.\n", passed, len(results))
	return 1
}

// printClientConfig renders a JSON snippet the user can paste into their
// MCP client configuration. The auth token is partially masked.
func printClientConfig(cfg config.Config, userID, authToken string) {
	masked := authToken
	if len(masked) > 8 {
		masked = masked[:4] + "..." + masked[len(masked)-4:]
	}
	configJSON := map[string]any{
		"mcpServers": map[string]any{
			"rocketchat": map[string]any{
				"command": "/path/to/rocketchat-ghost",
				"env": map[string]string{
					"ROCKETCHAT_URL":        cfg.RocketChatURL,
					"ROCKETCHAT_USER_ID":    userID,
					"ROCKETCHAT_AUTH_TOKEN": masked,
				},
			},
		},
	}
	out, _ := json.MarshalIndent(configJSON, "  ", "  ")
	fmt.Println("  " + string(out))
}
