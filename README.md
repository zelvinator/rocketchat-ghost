# rocketchat-mcp

An [MCP](https://modelcontextprotocol.org/) server for Rocket.Chat. It connects
to a Rocket.Chat workspace over the REST API. It gives your MCP client read-only
access to rooms and message history. The server provides MCP over `stdio`
(default) or streamable HTTP.

**Read-only.** The server has no write tools. No tool can change Rocket.Chat
state. The server sends your access token with every request. It can see exactly
what your account can see, and no more.

## What you can ask it

After you connect the server, write to your MCP client in normal language. The
client selects the tool.

- "Which Rocket.Chat user does this server act as?"
- "List the channels I can read."
- "List the private groups I can read."
- "Show my direct messages, most recent first."
- "Read the last 50 messages in #general."
- "Read the messages in #general from last week."
- "Search #general for messages from alice that mention deploy."

See [docs/tools.md](docs/tools.md) for the full tool reference.

## Quickstart

You need a Rocket.Chat workspace URL, a personal access token, your user ID,
and an MCP client. Step 1 gets the token and user ID in one visit.

### 1. Get your token and user ID

In your Rocket.Chat workspace, open your avatar menu and go to
**Profile > Personal Access Tokens**.

1. Enter a name for the token.
2. Select **Ignore Two Factor Authentication** unless your workspace requires
   the code.
3. Click **Add**. Then click **Verify** and enter your password or 2FA code.

Copy both values now:

- **Personal access token** — a long string
- **User ID** — for example `rbAXPnMktTFbNpwtJ`

The token has the same permissions as your account. It can see every room that
your account can see. If you lose either value, revoke the token and create a
new one.

### 2. Install

On Linux or macOS, run:

```sh
curl -fsSL https://raw.githubusercontent.com/zelvinator/rocketchat-mcp/main/install.sh | sh
```

The script downloads the latest release for your system, expands it, and
prints the path to the binary. Record the path. Step 3 needs it.

On Windows, download the `.zip` from the
[releases page](https://github.com/zelvinator/rocketchat-mcp/releases),
expand it, and record the path to `rocketchat-mcp.exe`.

If you prefer not to run a downloaded script, the
[releases page](https://github.com/zelvinator/rocketchat-mcp/releases) has a
`tar.gz` for your system. Expand it and use the binary inside. Compare the
SHA-256 checksum with `checksums.txt` on the same page.

### 3. Connect your client

You need three values: the workspace URL, the token, and the user ID from
step 1. You also need the binary path from step 2.

#### Claude Code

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

`--scope user` makes the server available in every project. Remove that flag
to limit the server to the current project.

Inside a Claude Code session, run `/mcp`. Select `rocketchat` to see its
tools.

#### Claude Desktop

In Claude Desktop, open the **Claude** menu in the system menu bar. Go to
**Settings > Developer > Edit Config**. That button creates the file if it
does not exist.

- macOS: `~/Library/Application Support/Claude/claude_desktop_config.json`
- Windows: `%APPDATA%\Claude\claude_desktop_config.json`

Add the `rocketchat` entry under the existing `mcpServers` object.
Do not replace the whole file.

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

#### Another client

Any client that starts a local `stdio` server works. Pass the binary path as
the command and the three `ROCKETCHAT_*` variables as environment variables.
See [docs/configuration.md](docs/configuration.md) for the full list.

### 4. Test

Ask your client: **"Which Rocket.Chat user does this server act as?"**

That calls `rocketchat_me`. A working setup returns your account:

```
Rocket.Chat user your-username (your-user-id)
```

If you get an error, see [docs/troubleshooting.md](docs/troubleshooting.md).

## Documentation

- [docs/tools.md](docs/tools.md) — tool reference with parameter tables
- [docs/configuration.md](docs/configuration.md) — environment variables, tuning, retries, response cache, command-line flags, HTTP transport
- [docs/troubleshooting.md](docs/troubleshooting.md) — common errors and fixes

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
