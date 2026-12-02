<div align="center">

# rocketchat-ghost

</div>

[![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![GitHub Release](https://img.shields.io/github/v/release/zelvinator/rocketchat-ghost)](https://github.com/zelvinator/rocketchat-ghost/releases)

> Haunting your channels since 2026. Read-only access to your Rocket.Chat workspace from any MCP client.

**rocketchat-ghost** is an [MCP](https://modelcontextprotocol.org/) server that
connects to a Rocket.Chat workspace over its REST API and exposes read-only
tools for listing rooms, reading message history, and searching inside a room.
The server speaks MCP over `stdio` (default) or streamable HTTP.

---

## Documentation

- [Quick Start](#quick-start) — install, verify, connect in under five minutes
- [The AI's Perspective](#the-ais-perspective) — what tools your assistant gets
- [Configuration Reference](#configuration-reference) — environment variables and flags
- [Tool Reference](#tool-reference) — parameters and return shapes
- [Troubleshooting](#troubleshooting) — common first-run failures

---

## Security Notice

**This server is read-only.** It cannot send messages, create rooms, or modify
any Rocket.Chat state. The token you provide has the same permissions as your
own account — the server can only see what you already see.

- Your credentials are sent with every API request but are never logged.
- The server starts without credentials so misconfiguration is visible before
  any tool is called.
- Use `-log-level debug` to inspect requests during setup; the auth token is
  redacted in logs.

---

## Why rocketchat-ghost?

### Key Benefits

- **Read-only by design** — nothing the server does can change Rocket.Chat state
- **Works with any MCP client** — Claude Desktop, Cursor, Claude Code, and any
  client that speaks stdio or streamable HTTP
- **Time-bounded history** — read exactly the window you need with cursor pagination
- **Rocket.Chat's own search syntax** — `from:`, `mention:`, `has:url`, and more
- **Rate-limit aware** — honors `Retry-After` on 429 responses with a bounded retry budget
- **Built-in validation** — `--doctor` verifies your setup end-to-end before you wire it into a client

---

## Quick Start

### 1. Install

Download a release for your platform from the
[GitHub Releases](https://github.com/zelvinator/rocketchat-ghost/releases) page
and extract it:

```bash
curl -LO https://github.com/zelvinator/rocketchat-ghost/releases/latest/download/rocketchat-ghost_0.1.0_linux_amd64.tar.gz
tar -xzf rocketchat-ghost_0.1.0_linux_amd64.tar.gz
```

Archives are available for `linux/amd64`, `linux/arm64`, `darwin/amd64`,
`darwin/arm64`, and `windows/amd64`.

Alternatively, build from source if you have Go 1.25 or newer:

```bash
git clone git@github.com:zelvinator/rocketchat-ghost.git
cd rocketchat-ghost
make build   # produces bin/rocketchat-ghost
```

### 2. Create your credentials

The server talks to Rocket.Chat as *you*. You need two values from your
Rocket.Chat workspace:

**The token**

1. Open your Rocket.Chat workspace in a browser and click your avatar
   (bottom-left).
2. Go to **My Account** (or **Account**) → **Personal Access Tokens**.
3. Click **Add** (or **New token**), give it a name like `rocketchat-ghost`,
   and save.
4. Copy the **Token** value it shows. You will not see it again.

**The user ID**

On the same Personal Access Tokens page, look at the table row for your
token — the **User ID** column shows the ID you need. It looks something
like `aBcDeFgHiJkLmNoPq`.

> If you do not see a User ID column, go to **My Account** → **Profile**;
> the user ID may be listed there instead.

### 3. Verify with --doctor

Run the built-in doctor before wiring the server into any client:

```bash
export ROCKETCHAT_URL="https://your-workspace.rocket.chat"
export ROCKETCHAT_USER_ID="your-user-id"
export ROCKETCHAT_AUTH_TOKEN="your-personal-access-token"

./rocketchat-ghost --doctor
```

It checks that the URL is well-formed, the credentials are set, the
Rocket.Chat API is reachable, and the token authenticates. On success it
prints a ready-to-paste MCP client configuration with your values filled
in. Exit status is `0` when everything passes, `1` otherwise.

```
rocketchat-ghost doctor

  ✓ ROCKETCHAT_URL
  ✓ ROCKETCHAT_USER_ID and ROCKETCHAT_AUTH_TOKEN
  ✓ Rocket.Chat reachable
  ✓ Authentication

All checks passed. Paste this into your MCP client config:

  {
    "mcpServers": {
      "rocketchat": {
        "command": "/path/to/rocketchat-ghost",
        "env": {
          "ROCKETCHAT_URL": "https://your-workspace.rocket.chat",
          "ROCKETCHAT_USER_ID": "your-user-id",
          "ROCKETCHAT_AUTH_TOKEN": "abcd...wxyz"
        }
      }
    }
  }
```

### 4. Connect to Your AI Assistant

Add the server to your AI tool's MCP configuration:

```json
{
  "mcpServers": {
    "rocketchat": {
      "command": "/path/to/rocketchat-ghost",
      "env": {
        "ROCKETCHAT_URL": "https://your-workspace.rocket.chat",
        "ROCKETCHAT_USER_ID": "your-user-id",
        "ROCKETCHAT_AUTH_TOKEN": "your-personal-access-token"
      }
    }
  }
}
```

> **Note:** Use absolute paths. Restart your AI tool after saving the configuration.

**Claude Desktop** — edit `claude_desktop_config.json` (macOS:
`~/Library/Application Support/Claude/`, Windows:
`%APPDATA%\Claude\`).

**Cursor** — add the same JSON block to `.cursor/mcp.json` (project) or
`~/.cursor/mcp.json` (global), then reload the window.

**Claude Code** — add the server from the terminal instead:

```bash
claude mcp add rocketchat \
  --env ROCKETCHAT_URL=https://your-workspace.rocket.chat \
  --env ROCKETCHAT_USER_ID=your-user-id \
  --env ROCKETCHAT_AUTH_TOKEN=your-personal-access-token \
  -- /path/to/rocketchat-ghost
```

---

## The AI's Perspective

Once connected, your AI assistant has access to six tools:

| Tool | What it does |
|---|---|
| `ping` | Health check — no credentials required. |
| `rocketchat_me` | Returns the user that owns the token. Use it to verify credentials work. |
| `rocketchat_list_channels` | Lists public channels (and private groups with `include_private`). |
| `rocketchat_list_dms` | Lists direct message rooms, most recent first. |
| `rocketchat_list_messages` | Reads messages from any room, newest first, with time bounds and pagination. |
| `rocketchat_search_messages` | Searches one room using Rocket.Chat's filter syntax. |

The AI does not need to know how Rocket.Chat's API works. It just asks
*"What was discussed in #devops this week?"* and the server handles
authentication, pagination, and rate limiting.

**Example session:**

> "What was discussed in the #devops channel this week?"

The LLM calls the tools in order and reports back:

1. `rocketchat_list_channels` → finds the room ID for `#devops`.
2. `rocketchat_list_messages` with `room_id` and a `before`/`after` range →
   returns the week's messages, newest first.
3. Summarises the result for you.

> "Did anyone share a link about Karpenter in #devops last month?"

1. `rocketchat_list_channels` → finds the room ID.
2. `rocketchat_search_messages` with `query: "has:url"` and the date range
   from the question → returns matching messages.

---

## Configuration Reference

### Environment variables

| Variable | Required | Description |
| --- | --- | --- |
| `ROCKETCHAT_URL` | no | Base URL of the workspace. Defaults to `http://localhost:3000`. Must use `http` or `https` and include a host. |
| `ROCKETCHAT_USER_ID` | yes, for tools | ID of the user that owns the access token. |
| `ROCKETCHAT_AUTH_TOKEN` | yes, for tools | Rocket.Chat personal access token. |

The server starts without credentials so the `ping` tool stays usable during
configuration. Any other tool returns an error until both credential variables
are set.

A complete starter file lives in [`.env.example`](.env.example) at the repo root.

### Command-line flags

```
rocketchat-ghost [flags]

  -transport string   transport to use: "stdio" or "http" (default "stdio")
  -addr string        listen address for -transport=http (default ":8080")
  -log-level string   log level: debug, info, warn, or error (default "info")
  --doctor            validate configuration and Rocket.Chat connectivity, then exit
  --version           print the version and exit
```

The HTTP transport exposes a stateless MCP endpoint at `POST /mcp` and a
plain-text `GET /healthz` probe. Each request gets a temporary session;
the server does not store per-client state. The server shuts down cleanly
on `SIGINT` or `SIGTERM`, giving in-flight requests ten seconds to complete.

---

## Tool Reference

### `rocketchat_list_channels`

| Field | Type | Default | Description |
| --- | --- | --- | --- |
| `limit` | int | 50 | Maximum number of rooms to return. Capped at 100. |
| `include_private` | bool | false | When true, also list private groups. |

Returns a `channels` array. Each entry includes `id`, `name`, `type` (`channel`
or `group`), `messages`, `users`, `read_only`, `created_at`, `updated_at`, and
`last_message_at` in RFC 3339.

### `rocketchat_list_dms`

| Field | Type | Default | Description |
| --- | --- | --- | --- |
| `limit` | int | 50 | Maximum number of direct message rooms. Capped at 100. |

Returns a `dms` array sorted by the time of the most recent message. Each entry
includes `id`, `name` (comma-separated participant usernames), `usernames`,
`messages`, `users`, `created_at`, `updated_at`, and `last_message_at`.

### `rocketchat_list_messages`

| Field | Type | Description |
| --- | --- | --- |
| `room_id` | string | Required. Room ID from `rocketchat_list_channels` or `rocketchat_list_dms`. |
| `limit` | int | Page size. Default 50, capped at 100. |
| `before` | string | Exclusive RFC 3339 upper bound. Pass `next_before` from the previous response to page back in time. |
| `after` | string | Exclusive RFC 3339 lower bound. |

Returns a `messages` array. Each entry includes `id`, `author`, `author_name`,
`text`, `timestamp`, and `attachments`. The response also includes `has_more`
and, when true, `next_before` for the next page. `after` must be earlier than
`before`.

### `rocketchat_search_messages`

| Field | Type | Description |
| --- | --- | --- |
| `room_id` | string | Required. Room ID to search in. |
| `query` | string | Rocket.Chat search text. Supports `from:`, `mention:`, `before:`, `after:`, `on:`, `has:star`, `has:url`, `is:pinned`, and `order:asc\|desc`; quote a phrase to match it whole. |
| `author` | string | Shorthand for `from:<username>`. Cannot be combined with a `from:` filter already in `query`. |
| `limit` | int | Page size. Default 50, capped at 100. |
| `offset` | int | Results to skip. Pass `next_offset` from the previous response. |

Returns a `messages` array. The response also includes `has_more` and, when
true, `next_offset` for the next page.

---

## Troubleshooting

**`--doctor` says "Rocket.Chat reachable" failed**

The URL is wrong or the workspace is behind a VPN/firewall. Test with
`curl https://your-workspace.rocket.chat/api/v1/info` — you should get a
JSON response.

**`--doctor` says "Authentication" failed with HTTP 401**

The user ID does not match the token. Both values come from the same
Personal Access Tokens page in Rocket.Chat. If you copied the user ID from
your profile page instead, try the one shown next to the token.

**Tools return "ROCKETCHAT_USER_ID and ROCKETCHAT_AUTH_TOKEN are required"**

The MCP client was not started with both environment variables. Check the
client config for typos, then restart the client — the server reads its
environment once at start-up.

**The LLM says it cannot see any Rocket.Chat tools**

The server may not have started. Check your MCP client's logs (Claude
Desktop: `~/Library/Logs/Claude/mcp*.log` on macOS) for connection errors.
Run `./rocketchat-ghost --doctor` to confirm the binary works standalone.

**Search returns empty results for text you know is there**

Rocket.Chat's search may not index recent messages immediately. Try
`rocketchat_list_messages` with a time range instead.

**HTTP 429 responses**

The server retries automatically (up to two times) with the workspace's
`Retry-After` value. If a call still fails with `RateLimitError`, the error
includes the remaining wait time — try again after that interval.

---

## Contributing

1. Clone the repository and enable the pre-commit hook:
   ```bash
   git config core.hooksPath hooks
   ```
2. Create a feature branch from `main`.
3. Make your changes, then commit — the hook runs `gofmt`, `go vet`, and
   `go test` automatically.
4. Submit a pull request.

See [CONTRIBUTING.md](CONTRIBUTING.md) for project layout, building from
source, and details on adding new tools.

## License

[MIT License](LICENSE)
