# rocketchat-mcp

An [MCP](https://modelcontextprotocol.org/) server for Rocket.Chat. It connects
to a Rocket.Chat workspace over its REST API and exposes read-only tools for
listing rooms, reading message history, and searching inside a room. The server
speaks MCP over `stdio` (default) or streamable HTTP.

## Features

- Read-only access to channels, private groups, and direct messages
- Time-bounded message history with cursor pagination
- In-room full-text search using Rocket.Chat's own filter syntax
- Two transports: `stdio` for local MCP clients, streamable HTTP for shared use
- Honors Rocket.Chat `Retry-After` on `429` responses, with a bounded retry
  budget so a tool call never blocks longer than five seconds
- No write tools: nothing the server does can change Rocket.Chat state

## Quickstart

### 1. Create a personal access token

The server talks to Rocket.Chat as *you*. You need two values from your
Rocket.Chat workspace:

**a. The token**

1. Open your Rocket.Chat workspace in a browser and click your avatar
   (bottom-left).
2. Go to **My Account** (or **Account**) → **Personal Access Tokens**.
3. Click **Add** (or **New token**), give it a name like `rocketchat-mcp`,
   and save.
4. Copy the **Token** value it shows. You will not see it again.

**b. The user ID**

On the same Personal Access Tokens page, look at the table row for your
token — the **User ID** column shows the ID you need. It looks something
like `aBcDeFgHiJkLmNoPq`.

> If you do not see a User ID column, go to **My Account** → **Profile**;
> the user ID may be listed there instead.

The server sends the token with every request, so the token's permissions
are the same as yours. It can only read rooms and messages you can already
see.

### 2. Install the binary

Download a release for your platform from the
[GitHub releases page](https://github.com/zelvinator/rocketchat-mcp/releases)
and extract it:

```bash
curl -LO https://github.com/zelvinator/rocketchat-mcp/releases/latest/download/rocketchat-mcp_0.1.0_linux_amd64.tar.gz
tar -xzf rocketchat-mcp_0.1.0_linux_amd64.tar.gz
```

The archive expands to `rocketchat-mcp` and a copy of `README.md`. Archives
are available for `linux/amd64`, `linux/arm64`, `darwin/amd64`,
`darwin/arm64`, and `windows/amd64`.

Alternatively, build from source if you have Go 1.25 or newer:

```bash
git clone git@github.com:zelvinator/rocketchat-mcp.git
cd rocketchat-mcp
make build   # produces bin/rocketchat-mcp
```

### 3. Verify your setup

Run the built-in doctor before wiring the server into any client:

```bash
export ROCKETCHAT_URL="https://your-workspace.rocket.chat"
export ROCKETCHAT_USER_ID="your-user-id"
export ROCKETCHAT_AUTH_TOKEN="your-personal-access-token"

./rocketchat-mcp -doctor
```

It checks that the URL is well-formed, the credentials are set, the
Rocket.Chat API is reachable, and the token authenticates. On success it
prints a ready-to-paste MCP client configuration with your values filled
in. Exit status is `0` when everything passes, `1` otherwise.

```
rocketchat-mcp doctor

  ✓ ROCKETCHAT_URL
  ✓ ROCKETCHAT_USER_ID and ROCKETCHAT_AUTH_TOKEN
  ✓ Rocket.Chat reachable
  ✓ Authentication

All checks passed. Paste this into your MCP client config:

  {
    "mcpServers": {
      "rocketchat": {
        "command": "/path/to/rocketchat-mcp",
        "env": {
          "ROCKETCHAT_URL": "https://your-workspace.rocket.chat",
          "ROCKETCHAT_USER_ID": "your-user-id",
          "ROCKETCHAT_AUTH_TOKEN": "abcd...wxyz"
        }
      }
    }
  }
```

### 4. Wire it into your MCP client

Use the path to the extracted binary and the credentials from step 1. The
JSON block below works for most clients; pick the tab for yours if you want
a copy-paste example.

**Claude Desktop** — edit `claude_desktop_config.json` (macOS:
`~/Library/Application Support/Claude/`, Windows:
`%APPDATA%\Claude\`), then restart the app.

```json
{
  "mcpServers": {
    "rocketchat": {
      "command": "/path/to/rocketchat-mcp",
      "env": {
        "ROCKETCHAT_URL": "https://your-workspace.rocket.chat",
        "ROCKETCHAT_USER_ID": "your-user-id",
        "ROCKETCHAT_AUTH_TOKEN": "your-personal-access-token"
      }
    }
  }
}
```

**Cursor** — add the same JSON block to `.cursor/mcp.json` (project) or
`~/.cursor/mcp.json` (global), then reload the window.

**Claude Code** — add the server from the terminal instead:

```bash
claude mcp add rocketchat \
  --env ROCKETCHAT_URL=https://your-workspace.rocket.chat \
  --env ROCKETCHAT_USER_ID=your-user-id \
  --env ROCKETCHAT_AUTH_TOKEN=your-personal-access-token \
  -- /path/to/rocketchat-mcp
```

Other clients that speak stdio MCP use the same shape: a command, no args,
and the three environment variables above.

`ROCKETCHAT_URL` must include the scheme (`https://` or `http://`) and the
hostname; the server strips any trailing slash. All three variables are read
once at start-up, so restart the MCP server after editing them.

After restart, `rocketchat_me` should report the user that owns the token.

## Configuration

| Variable | Required | Description |
| --- | --- | --- |
| `ROCKETCHAT_URL` | no | Base URL of the workspace. Defaults to `http://localhost:3000`. Must use `http` or `https` and include a host. |
| `ROCKETCHAT_USER_ID` | yes, for tools | ID of the user that owns the access token. Without it, every tool that calls Rocket.Chat fails with `ROCKETCHAT_USER_ID and ROCKETCHAT_AUTH_TOKEN are required`. |
| `ROCKETCHAT_AUTH_TOKEN` | yes, for tools | Rocket.Chat personal access token. |

The server starts without credentials so the `ping` tool stays usable during
configuration. Any other tool returns an error until both credential variables
are set.

A complete starter file lives in `.env.example` at the repo root.

## Command-line flags

```
rocketchat-mcp [flags]

  -transport string   transport to use: "stdio" or "http" (default "stdio")
  -addr string        listen address for -transport=http (default ":8080")
  -log-level string   log level: debug, info, warn, or error (default "info")
  -doctor             validate configuration and Rocket.Chat connectivity, then exit
  -version            print the version and exit
```

The HTTP transport exposes a stateless MCP endpoint at `/mcp` and a plain-text
`/healthz` probe that returns `ok\n`. Each request gets a temporary session;
the server does not store per-client state.

## Tools

| Tool | Description |
| --- | --- |
| `ping` | Health check. Returns `{ "status": "pong" }`. |
| `rocketchat_me` | Return the user that owns the configured credentials. Use it to verify the token works. |
| `rocketchat_list_channels` | List public channels, and private groups when `include_private` is set. Sorted by name; capped at 100 rooms. |
| `rocketchat_list_dms` | List direct message rooms, most recent first. Capped at 100 rooms. |
| `rocketchat_list_messages` | Read messages from a channel, private group, or direct message, newest first. Supports an exclusive time range and cursor pagination. |
| `rocketchat_search_messages` | Search one room using Rocket.Chat's search syntax. Supports `from:`, `mention:`, `before:`, `after:`, `on:`, `has:star`, `has:url`, `is:pinned`, and `order:asc\|desc`. Paginates with `offset` and `next_offset`. |

### Tool reference

#### `rocketchat_list_channels`

| Field | Type | Default | Description |
| --- | --- | --- | --- |
| `limit` | int | 50 | Maximum number of rooms to return. Capped at 100. |
| `include_private` | bool | false | When true, also list private groups. |

Returns a `channels` array. Each entry includes `id`, `name`, `type` (`channel`
or `group`), `messages`, `users`, `read_only`, `created_at`, `updated_at`, and
`last_message_at` in RFC 3339.

#### `rocketchat_list_dms`

| Field | Type | Default | Description |
| --- | --- | --- | --- |
| `limit` | int | 50 | Maximum number of direct message rooms. Capped at 100. |

Returns a `dms` array sorted by the time of the most recent message. Each entry
includes `id`, `name` (comma-separated participant usernames), `usernames`,
`messages`, `users`, `created_at`, `updated_at`, and `last_message_at`.

#### `rocketchat_list_messages`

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

#### `rocketchat_search_messages`

| Field | Type | Description |
| --- | --- | --- |
| `room_id` | string | Required. Room ID to search in. |
| `query` | string | Rocket.Chat search text. Supports the filters listed above; quote a phrase to match it whole. |
| `author` | string | Shorthand for `from:<username>`. Cannot be combined with a `from:` filter already in `query`. |
| `limit` | int | Page size. Default 50, capped at 100. |
| `offset` | int | Results to skip. Pass `next_offset` from the previous response. |

Returns a `messages` array. The response also includes `has_more` and, when
true, `next_offset` for the next page.

## Recommended workflow

Most sessions follow the same shape:

1. Call `rocketchat_me` once to confirm the credentials work.
2. Call `rocketchat_list_channels` (and optionally `rocketchat_list_dms`) to
   find the room IDs you need.
3. Call `rocketchat_list_messages` to read the room, paging with `before` and
   `next_before` until you have enough history.
4. Call `rocketchat_search_messages` to look up specific messages, combining
   text with `from:<user>` or `mention:<user>` filters.

## Example session

Once the server is running, an LLM with MCP access can do things like this
without you leaving the chat:

> "What was discussed in the #devops channel this week?"

The LLM calls the tools in order and reports back:

1. `rocketchat_list_channels` → finds the room ID for `#devops`.
2. `rocketchat_list_messages` with `room_id` and a `before`/`after` range →
   returns the week's messages, newest first.
3. Summarises the result for you.

> "Did anyone share a link about Karpenter in #devops last month?"

1. `rocketchat_list_channels` → finds the room ID.
2. `rocketchat_search_messages` with `query: "has:url"`, `author` set if you
   want a specific person, and the date range from the question →
   returns matching messages.

Because the server is read-only, the worst a mistake can do is show you
something you already had permission to see.

## Troubleshooting

**`-doctor` says "Rocket.Chat reachable" failed**

The URL is wrong or the workspace is behind a VPN/firewall. Test with
`curl https://your-workspace.rocket.chat/api/v1/info` — you should get a
JSON response.

**`-doctor` says "Authentication" failed with HTTP 401**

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
Run `./rocketchat-mcp -doctor` to confirm the binary works standalone.

**Search returns empty results for text you know is there**

Rocket.Chat's search may not index recent messages immediately. Try
`rocketchat_list_messages` with a time range instead.

## Errors and rate limits

- Tools return a structured error when credentials are missing, the API call
  fails (`success=false`), or the response cannot be decoded.
- On HTTP `429`, the server waits up to the value of `Retry-After` (or the
  Rocket.Chat-default backoff of 500 ms, 1 s, 2 s) and retries. After at most
  two retries, or when the wait would exceed five seconds, the call fails
  with `RateLimitError`. The error includes the remaining `Retry-After` so
  the caller can decide when to try again.
- Each HTTP request has a 30-second timeout.

## HTTP transport

Run the server with `-transport http` to expose the MCP endpoint:

```bash
rocketchat-mcp -transport http -addr :8080
```

Endpoints:

- `POST /mcp` — streamable HTTP MCP endpoint, stateless.
- `GET /healthz` — returns `ok\n` with `Content-Type: text/plain; charset=utf-8`.

The server shuts down cleanly on `SIGINT` or `SIGTERM`, giving in-flight
requests ten seconds to complete.

## Building from source

Requirements: Go 1.25 or newer.

```bash
make build           # produces bin/rocketchat-mcp
make test            # runs go test ./...
make vet             # runs go vet ./...
make fmt             # runs go fmt ./...
make run             # runs the server over stdio
make run-http        # runs the server over HTTP on :8080
```

The release pipeline builds archives for `linux/amd64`, `linux/arm64`,
`darwin/amd64`, `darwin/arm64`, and `windows/amd64`, then uploads them to a
GitHub release together with a `checksums.txt`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, project layout,
testing, and how to submit a pull request.

## License

Distributed under the [MIT License](LICENSE).
