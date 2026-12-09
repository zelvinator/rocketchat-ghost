# rocketchat-ghost

> Haunting your coworkers. Hunting the past. Hurting no-one.

An [MCP](https://modelcontextprotocol.org/) server for Rocket.Chat. It connects
to a Rocket.Chat workspace over the REST API. It gives your MCP client read-only
access to rooms and message history. The server provides MCP over `stdio`
(default) or streamable HTTP.

## What you can ask it

Your channels hold thousands of messages. You need the one from last Tuesday
that mentions the API change. Ask your AI instead of scrolling.

- "What did alice say about the API change last week?"
- "Find the deploy status from #deploys on Friday."
- "Who mentioned the outage in #incidents?"
- "What have I done this week based on my Rocket.Chat history?"
- "Show me the last 50 messages in #general."

See [docs/tools.md](docs/tools.md) for the full tool reference.

## Quickstart

You need a Rocket.Chat workspace URL, a personal access token, your user ID,
and an MCP client. Step 1 gets the token and user ID in one visit.

### 1. Get your token and user ID

In your Rocket.Chat workspace, open your avatar menu and go to
**Profile > Personal Access Tokens**.

1. Enter a name for the token.
2. Select **Ignore Two Factor Authentication**. The server cannot enter a 2FA
   code. Without this, API calls fail on workspaces that enforce 2FA.
3. Click **Add**. Then click **Verify** and enter your password or 2FA code.

Copy both values now:

- **Personal access token** — a long string
- **User ID** — for example `wXkZqLmNrStUvAyB`

Rocket.Chat does not offer scoped tokens. The token has the same permissions
as your account. It can see every room that your account can see. This server
calls only read-only API methods. It cannot send messages or change settings.
If you lose either value, revoke the token and create a new one.

### 2. Install

Pick the method that fits your setup. You will need the binary path in
step 3.

**Pre-built binary** (no Go required):

Download the archive for your system from the
[releases page](https://github.com/zelvinator/rocketchat-ghost/releases).
Expand it. Compare the SHA-256 checksum with `checksums.txt` on the same
page. On Windows, the binary is `rocketchat-mcp.exe`.

**Build from source** (requires Go 1.25+):

Clone the repository from GitHub or Forgejo, then run:

```sh
go install ./cmd/rocketchat-mcp
```

The binary lands in `$(go env GOPATH)/bin/rocketchat-mcp`.

### 3. Connect your client

#### Claude Code

```sh
claude mcp add rocketchat \
  --transport stdio \
  --scope user \
  --env ROCKETCHAT_URL=https://your-workspace.rocket.chat \
  --env ROCKETCHAT_USER_ID=your-user-id \
  --env ROCKETCHAT_AUTH_TOKEN=your-personal-access-token \
  -- /path/to/rocketchat-mcp
```

`--scope user` makes the server available in every project.

Inside a Claude Code session, run `/mcp`. Select `rocketchat` to see its
tools.

#### Claude Desktop

In Claude Desktop, open the **Claude** menu in the system menu bar. Go to
**Settings > Developer > Edit Config**.

- macOS: `~/Library/Application Support/Claude/claude_desktop_config.json`
- Windows: `%APPDATA%\Claude\claude_desktop_config.json`

If the file already has an `mcpServers` object, add the `rocketchat` entry
inside it. If not, copy the JSON below. Do not replace the rest of the file.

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

## Hardening

The quickstart stores the token in plain text in the client configuration file.
For a single-user desktop setup this is the standard approach for MCP servers
and is acceptable. If you run the server on a shared host or want tighter
control, use the HTTP transport with a systemd **user** service instead. The
token then lives in one user-owned file with mode 0600 and the client config
carries no secret.

### Run as a user service (recommended for shared hosts)

1. Create the credential file in your user config:

   ```sh
   mkdir -p ~/.config/rocketchat-mcp
   cat > ~/.config/rocketchat-mcp/env <<'EOF'
   ROCKETCHAT_URL=https://your-workspace.rocket.chat
   ROCKETCHAT_USER_ID=your-user-id
   ROCKETCHAT_AUTH_TOKEN=your-personal-access-token
   EOF
   chmod 600 ~/.config/rocketchat-mcp/env
   ```

2. Create `~/.config/systemd/user/rocketchat-mcp.service`:

   ```ini
   [Unit]
   Description=Rocket.Chat MCP server (HTTP)

   [Service]
   EnvironmentFile=%h/.config/rocketchat-mcp/env
   ExecStart=%h/.local/bin/rocketchat-mcp -transport http -addr 127.0.0.1:8081
   Restart=on-failure
   NoNewPrivileges=yes
   PrivateTmp=yes

   [Install]
   WantedBy=default.target
   ```

3. Enable and start:

   ```sh
   systemctl --user daemon-reload
   systemctl --user enable --now rocketchat-mcp
   ```

   The service runs when you are logged in. To keep it running after
   logout (for a headless server), also run `sudo loginctl enable-linger $USER`.

4. Point your client at the HTTP endpoint instead of a binary command:

   ```sh
   claude mcp add rocketchat \
     --transport http \
     --url http://127.0.0.1:8081/mcp
   ```

   For Claude Desktop, use the `url` key instead of `command` and `env`:

   ```json
   {
     "mcpServers": {
       "rocketchat": {
         "url": "http://127.0.0.1:8081/mcp"
       }
     }
   }
   ```

The server binds to loopback only. Other machines on the network cannot
reach it. A caller that can reach the port acts as the configured token's
user, so the threat model shifts from "any process running as my user can
read the config file" to "any process on the host can reach port 8081" —
the credential file has cleaner permissions and is not read by the client
at all, but loopback is shared across the host, so the port is not
user-isolated by itself.

### Wrapper script (stdio without plaintext in the client config)

If you want stdio transport without a service, a wrapper script reads the
token from a protected file and execs the binary. The client config
references only the script path:

```sh
#!/bin/sh
# ~/.local/bin/rocketchat-mcp-wrapper — chmod 700
set -a
. ~/.config/rocketchat-mcp/env
set +a
exec ~/.local/bin/rocketchat-mcp
```

Point the client at the wrapper. The credential file stays user-owned and
mode 0600.

### What this does not protect against

A process running as your user can still read `/proc/<pid>/environ` while
the server runs and see the token. Any local process can connect to a
loopback port regardless of which user owns it. The token is scoped to one
account with the permissions that account has; this server only calls
read-only API methods. For workspaces where you need per-client isolation,
use a separate bot account with a separate token per deployment.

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

[MIT](LICENSE)
