# rocketchat-mcp

An [MCP](https://modelcontextprotocol.org/) server for Rocket.Chat. It connects
to a Rocket.Chat workspace over the REST API. It gives your MCP client read-only
access to rooms and message history. The server speaks MCP over `stdio`
(default) or streamable HTTP.

**Read-only.** The server has no write tools. No tool can change Rocket.Chat
state. The server sends your access token with every request. It can see exactly
what your account can see, and no more.

## What you can ask it

After you connect the server, talk to your MCP client in normal language. The
client selects the tool.

- "Which Rocket.Chat user does this server act as?"
- "List the channels I can read."
- "List the private groups I can read."
- "Show my direct messages, most recent first."
- "Read the last 50 messages in #general."
- "Read the messages in #general from last week."
- "Search #general for messages from alice that mention deploy."

The prompts map to `rocketchat_me`, `rocketchat_list_channels`,
`rocketchat_list_dms`, `rocketchat_list_messages`, and
`rocketchat_search_messages`.

## Before you start

Collect these four items. The quickstart needs all of them.

| You need | Where it comes from |
| --- | --- |
| Rocket.Chat workspace URL | The address you open in a browser, for example `https://chat.example.com`. |
| Personal access token | Rocket.Chat, under **Profile > Personal Access Tokens**. Step 1 below. |
| User ID | Rocket.Chat shows it next to the token, once. Step 2 below. |
| An MCP client | Claude Code, Claude Desktop, or any client that starts a local `stdio` server. |

You need `curl` and `tar` on Linux or macOS. On Windows, use PowerShell.
Windows includes PowerShell.

## Quickstart

### 1. Create a personal access token

In your Rocket.Chat workspace, open your avatar menu and go to
**Profile > Personal Access Tokens**.

1. Enter a name for the token.
2. Choose how the token handles two-factor authentication. Select **Ignore Two
   Factor Authentication** unless your workspace requires the code.
3. Click **Add**. Then click **Verify** and enter your password or 2FA code.

Rocket.Chat shows the new token one time. Copy it before you leave the page. You
cannot read it again.

The token carries your account permissions. A token can see every room that
your account can see.

### 2. Copy your user ID

The server needs two values: the token and the ID of the user that owns it.
Rocket.Chat expects the token in the `X-Auth-Token` header and the user ID in
the `X-User-Id` header.

The token screen shows the user ID. Copy both values. A user ID looks like
`rbAXPnMktTFbNpwtJ`.

If you lose either value, revoke the token and create a new one.

### 3. Install the binary

Open the [releases page](https://github.com/zelvinator/rocketchat-mcp/releases)
and select the archive for your system:

| System | File |
| --- | --- |
| Linux, 64-bit Intel or AMD | `rocketchat-mcp_<version>_linux_amd64.tar.gz` |
| Linux, 64-bit ARM | `rocketchat-mcp_<version>_linux_arm64.tar.gz` |
| macOS, Intel | `rocketchat-mcp_<version>_darwin_amd64.tar.gz` |
| macOS, Apple Silicon | `rocketchat-mcp_<version>_darwin_arm64.tar.gz` |
| Windows, 64-bit | `rocketchat-mcp_<version>_windows_amd64.zip` |

`<version>` is the release number, for example `0.1.0`.

On Linux or macOS, this script reads the latest release, detects your system,
and downloads the correct file. It continues to work when a new version ships.

```sh
repo=zelvinator/rocketchat-mcp
version=$(curl -fsSL "https://api.github.com/repos/$repo/releases/latest" |
  sed -n 's|.*"tag_name": *"v\([^"]*\)".*|\1|p')
if [ -z "$version" ]; then
  echo "cannot read the latest release version" >&2
  exit 1
fi

case $(uname -s) in
  Linux)  os=linux ;;
  Darwin) os=darwin ;;
  *) echo "unsupported OS: $(uname -s)" >&2; exit 1 ;;
esac

case $(uname -m) in
  x86_64|amd64)  arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) echo "unsupported CPU: $(uname -m)" >&2; exit 1 ;;
esac

dir="rocketchat-mcp_${version}_${os}_${arch}"
curl -fsSL -O "https://github.com/$repo/releases/latest/download/${dir}.tar.gz"
tar -xzf "${dir}.tar.gz"

echo "binary: $PWD/$dir/rocketchat-mcp"
```

The archive expands to a folder. The folder holds the `rocketchat-mcp` binary
and a copy of this README. The last line prints the full path to the binary.
Write down the path. Steps 4 and 5 need it.

On Windows, expand the `.zip` file. The folder holds `rocketchat-mcp.exe` and a
copy of this README.

Compare the SHA-256 checksum of your download with the value in `checksums.txt`
on the same release page.

### 4. Connect it to Claude Code

Run this command. Replace the three placeholder values and the binary path.

```sh
claude mcp add \
  --transport stdio \
  --scope user \
  --env ROCKETCHAT_URL=https://your-workspace.rocket.chat \
  --env ROCKETCHAT_USER_ID=your-user-id \
  --env ROCKETCHAT_AUTH_TOKEN=your-personal-access-token \
  rocketchat \
  -- /path/to/rocketchat-mcp
```

`--scope user` makes the server available in every project. Remove that flag to
limit the server to the current project.

`ROCKETCHAT_URL` must include the scheme, `https://` or `http://`, and the host
name. The server removes any trailing slash.

Then show the registered server:

```sh
claude mcp get rocketchat
```

Inside a Claude Code session, run `/mcp` and select `rocketchat` to see its
tools.

### 5. Connect it to Claude Desktop

Open the configuration file. In Claude Desktop, open the **Claude** menu in the
system menu bar, then **Settings > Developer > Edit Config**. That button
creates the file if it does not exist.

The file lives here:

| System | Path |
| --- | --- |
| macOS | `~/Library/Application Support/Claude/claude_desktop_config.json` |
| Windows | `%APPDATA%\Claude\claude_desktop_config.json` |

Add the `rocketchat` entry under the existing `mcpServers` object. Merge it into
the file. Do not replace the whole file.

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

On Windows, write the path with doubled backslashes, as in
`C:\\Users\\you\\rocketchat-mcp`.

Quit Claude Desktop completely, then start it again. Claude Desktop reads the
file only at start-up.

### 6. Test that it works

Ask your client: **"Which Rocket.Chat user does this server act as?"**

That calls `rocketchat_me`. A working setup returns your account:

```
Rocket.Chat user your-username (your-user-id)
```

If you get an error, go to [Troubleshooting](#troubleshooting).

## Troubleshooting

Work through these in order. Find the message that matches your problem.

### `ROCKETCHAT_USER_ID and ROCKETCHAT_AUTH_TOKEN are required`

The client started the server without credentials. The `env` block must name
both variables, and each value must be non-empty. Then restart the client.
The server reads these variables once at start-up.

The `ping` tool still works without credentials. That behavior is correct. It
shows that the client reached the server, so the problem is configuration, not
the binary.

### The server does not appear, or lists no tools

The client could not start the binary.

- The `command` value must hold the full path that the installer printed in
  step 3.
- The file must be executable. Run `ls -l /path/to/rocketchat-mcp` to see the
  mode. If the file is not executable, run
  `chmod +x /path/to/rocketchat-mcp`.
- On macOS, Gatekeeper may block a binary that you downloaded in a browser.
  Remove the attribute with
  `xattr -d com.apple.quarantine /path/to/rocketchat-mcp`.
- Restart the client. Claude Desktop does not reload the configuration file.

### `ROCKETCHAT_URL: unsupported scheme`

The URL has no scheme. Write `https://chat.example.com`, not
`chat.example.com`.

### `ROCKETCHAT_URL: missing host`

The URL has no host name. Write `https://chat.example.com`, not `https://`.

### `rocketchat: HTTP 401`

The token or the user ID is wrong. The pair must match. A token from one account
does not work with the user ID of another. Create a new token and copy both
values from the same screen.

### A tool call fails with `rocketchat: rate limit reached`

Rocket.Chat limited the request. By default, the server makes five attempts
within 60 seconds. The error reports the wait time. Wait, then try again.

### The server rejects a time argument

Use RFC 3339, for example `2026-11-08T15:00:00Z`, or `YYYY-MM-DD`. The `after`
value must be earlier than the `before` value.

### The server prints nothing when you run it in a terminal

That behavior is normal. In `stdio` mode, the server waits for a client to send
requests over standard input. It logs one line, `serving MCP over stdio`, and
then waits. Press Ctrl+C to stop it. To see it answer, connect it to a client
instead.

### You want to see what the server does

Add `-log-level debug` to the command. The server writes logs to standard error.
Your MCP client usually captures that output.

## Tools

The server exposes six tools. No tool changes Rocket.Chat state.

| Tool | Description |
| --- | --- |
| `ping` | Health probe. Returns `{ "status": "pong" }`. Works without credentials. |
| `rocketchat_me` | Return the user that owns the configured credentials. Use it to test the token. |
| `rocketchat_list_channels` | List public channels, and private groups when you set `include_private`. Sorted by name. Capped at 100 rooms. |
| `rocketchat_list_dms` | List direct message rooms, most recent first. Capped at 100 rooms. |
| `rocketchat_list_messages` | Read messages from a channel, private group, or direct message, newest first. Supports an exclusive time range and cursor pagination. |
| `rocketchat_search_messages` | Search messages in one room with Rocket.Chat search filters. Paginates with `offset` and `next_offset`. |

Use `rocketchat_list_channels` or `rocketchat_list_dms` first. Then pass the
room ID to `rocketchat_list_messages` or `rocketchat_search_messages`.

### `rocketchat_me`

Takes no arguments. Returns `id`, `username`, and, when the workspace provides
them, `name` and `status`.

### `rocketchat_list_channels`

| Field | Type | Default | Description |
| --- | --- | --- | --- |
| `limit` | int | 50 | Maximum number of rooms to return. Capped at 100. |
| `include_private` | bool | false | When true, also list private groups. |

Returns a `channels` array. Each entry has `id`, `name`, `type` (`channel` or
`group`), `messages`, and `users`. When the workspace provides them, the entry
also has `read_only`, `created_at`, `updated_at`, and `last_message_at` in
RFC 3339 format.

### `rocketchat_list_dms`

| Field | Type | Default | Description |
| --- | --- | --- | --- |
| `limit` | int | 50 | Maximum number of direct message rooms. Capped at 100. |

Returns a `dms` array sorted by the time of the most recent message. Each entry
has `id`, `name` (comma-separated participant usernames), `usernames`,
`messages`, and `users`. When the workspace provides them, the entry also has
`created_at`, `updated_at`, and `last_message_at`.

### `rocketchat_list_messages`

| Field | Type | Description |
| --- | --- | --- |
| `room_id` | string | Required. Room ID from `rocketchat_list_channels` or `rocketchat_list_dms`. |
| `limit` | int | Page size. Default 50, capped at 100. |
| `before` | string | Exclusive RFC 3339 upper bound. Pass `next_before` from the previous response to page back in time. |
| `after` | string | Exclusive RFC 3339 lower bound. |

Returns a `messages` array. Each entry has `id`, `author`, `text`, `timestamp`,
and, when present, `attachments`. When the workspace provides it, the entry also
has `author_name`. The response also has `has_more` and, when true,
`next_before` for the next page. `after` must be earlier than `before`.

Both time arguments also accept `YYYY-MM-DD`.

An attachment can have `title`, `title_link`, `text`, `image_url`, `thumb_url`,
`audio_url`, `video_url`, and `fields`. Each field has a `title` and a `value`.

### `rocketchat_search_messages`

| Field | Type | Description |
| --- | --- | --- |
| `room_id` | string | Required. Room ID from `rocketchat_list_channels` or `rocketchat_list_dms`. |
| `query` | string | Search text. Supports `from:<username>`, `mention:<username>`, `before:DD/MM/YYYY`, `after:DD/MM/YYYY`, `on:DD/MM/YYYY`, `has:star`, `has:url`, `is:pinned`, and `order:asc\|desc`. Quote a phrase to match it whole. |
| `author` | string | Only messages from this username. Shorthand for `from:<username>`. Do not also put a `from:` filter in `query`. |
| `limit` | int | Page size. Default 50, capped at 100. |
| `offset` | int | Results to skip. Pass `next_offset` from the previous response. |

Set `query` or `author`. If you set both, the server combines them.

Returns a `messages` array with the same fields as `rocketchat_list_messages`.
The response also has `has_more` and, when true, `next_offset` for the next
page.

## Configuration

The server reads these credential variables.

| Variable | Required | Description |
| --- | --- | --- |
| `ROCKETCHAT_URL` | no | Base URL of the workspace. Defaults to `http://localhost:3000`. Must use `http` or `https` and include a host. |
| `ROCKETCHAT_USER_ID` | yes | ID of the user that owns the access token. Rocket.Chat shows it next to the token. |
| `ROCKETCHAT_AUTH_TOKEN` | yes | Rocket.Chat personal access token. |

The server starts without credentials so that `ping` stays usable during
configuration. Every other tool returns an error until you set both credential
variables.

The server reads these variables once at start-up. Restart your MCP client after
you change them.

### Tuning

| Variable | Default | Description |
| --- | --- | --- |
| `ROCKETCHAT_MAX_CONCURRENCY` | `4` | Maximum number of Rocket.Chat requests in flight at one time. |
| `ROCKETCHAT_RETRY_BUDGET` | `60s` | Time limit for one tool call, including retries. |
| `ROCKETCHAT_MAX_ATTEMPTS` | `5` | Maximum HTTP attempts for one request. |
| `ROCKETCHAT_CACHE_TTL` | `300s` | Lifetime of room metadata, room lists, and history pages with a `before` bound. Set to `0` to disable. |
| `ROCKETCHAT_LIVE_TTL` | `15s` | Lifetime of the newest history page and search results. Set to `0` to disable. |
| `ROCKETCHAT_CACHE_MAX_BYTES` | `64MiB` | Memory limit for the response cache. Accepts a byte count or a unit suffix such as `KB`, `MB`, `GB`, `KiB`, `MiB`, or `GiB`. Suffixes are 1024-based. |

The `ROCKETCHAT_MAX_CONCURRENCY`, `ROCKETCHAT_RETRY_BUDGET`, and
`ROCKETCHAT_MAX_ATTEMPTS` values must be greater than zero. The cache values
must not be negative. A `ROCKETCHAT_CACHE_MAX_BYTES` value of `0` uses the
default of 64 MiB.

A starter file lives in `.env.example` at the repository root. The server does
not read a `.env` file. Put the values in your MCP client configuration, as
steps 4 and 5 show.

### Retries

One tool call has a retry budget. The default budget is 60 seconds. The server
retries a `429` response, a retryable `5xx` status, or a transport error. It
stops at `ROCKETCHAT_MAX_ATTEMPTS` or when the budget ends.

A `429` response with `Retry-After` pauses all Rocket.Chat requests in the
process. When the retries run out, the error reports the wait time.

### Response cache

The server keeps JSON responses in memory. The cache holds only the fields that
the tools return. It never stores an error. Concurrent requests for the same
key share one load.

The cache does not store `rocketchat_me` responses. Room lists and closed
history pages use `ROCKETCHAT_CACHE_TTL`. The newest history page and search
results use `ROCKETCHAT_LIVE_TTL`.

## Command-line flags

```
rocketchat-mcp [flags]

  -transport string   transport to use: "stdio" or "http" (default "stdio")
  -addr string        listen address for -transport=http (default ":8080")
  -log-level string   log level: debug, info, warn, or error (default "info")
  -version            print the version and exit
```

## HTTP transport

Run the server with `-transport http` to expose the MCP endpoint:

```sh
rocketchat-mcp -transport http -addr :8080
```

Endpoints:

- `POST /mcp` is the streamable HTTP MCP endpoint. It is stateless.
- `GET /healthz` returns `ok` followed by a newline, with
  `Content-Type: text/plain; charset=utf-8`.

Each request gets a temporary session. The server stores no per-client state.
It shuts down cleanly on `SIGINT` or `SIGTERM` and gives in-flight requests ten
seconds to complete.

Point an HTTP client at `http://localhost:8080/mcp`.

The HTTP transport has no authentication of its own. It sends the configured
Rocket.Chat credentials with every request. Do not expose the endpoint to
untrusted networks.

## Building from source

Requirements: Go 1.25 or newer.

```sh
make build           # produces bin/rocketchat-mcp
make test            # runs go test ./...
make vet             # runs go vet ./...
make fmt             # runs go fmt ./...
make run             # runs the server over stdio
make run-http        # runs the server over HTTP on :8080
```

## License

See the repository for license terms.
