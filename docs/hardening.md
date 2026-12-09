# Hardening

The quickstart stores the token in plain text in the client config. This is
the standard approach for MCP servers and is fine on a single-user desktop.
On a shared host, move the token out of the client config with one of the
options below.

## Option 1: systemd user service (HTTP transport)

1. Store credentials in a user-owned file:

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
   Description=Rocket.Chat MCP server

   [Service]
   EnvironmentFile=%h/.config/rocketchat-mcp/env
   ExecStart=%h/.local/bin/rocketchat-mcp -transport http -addr 127.0.0.1:8081
   Restart=on-failure

   [Install]
   WantedBy=default.target
   ```

3. `systemctl --user enable --now rocketchat-mcp`

4. Add the server to your client with the HTTP URL — no credentials in the
   client config:

   ```sh
   claude mcp add --transport http rocketchat http://127.0.0.1:8081/mcp
   ```

   For headless hosts, also run `sudo loginctl enable-linger $USER` so the
   service survives logout.

## Option 2: wrapper script (stdio transport)

A wrapper reads the credential file and execs the binary. The client config
references only the script path:

```sh
#!/bin/sh
# ~/.local/bin/rocketchat-mcp-wrapper — chmod 700
set -a
. ~/.config/rocketchat-mcp/env
set +a
exec ~/.local/bin/rocketchat-mcp
```

## Residual risk

A process running as your user can read `/proc/<pid>/environ` while the
server runs. Any local process can connect to a loopback port. The token
has the permissions of its account; this server only calls read-only API
methods. For per-client isolation, use a separate bot account and token per
deployment.
