# Hardening

The quickstart stores the token in plain text in the client config (for
example `~/.claude.json`). Any process running as your user can read it —
including AI agents themselves. An agent that has shell or file access can
`cat` the config, read the token, and use it outside the MCP server's
read-only scope. If your agent runs code or has unrestricted file access,
move the token out of the client config with one of the options below.

Both options work the same way: the credential lives in a separate file
that the client config never references by content, only by path.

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

Neither option stops an agent from reading the credential file directly if
it has unrestricted file access — `~/.config/rocketchat-mcp/env` is still
readable by any process as your user. What they remove is the passive
exposure of the token sitting in a well-known config file the agent reads
on every start. To bound the damage if the credential is read anyway:

- Use a dedicated bot account, not your personal account. The bot's room
  membership is the data boundary.
- This server only calls read-only API methods, but the token itself has
  full account permissions — the MCP server does not restrict it.
- For real isolation, run the MCP server on a separate host or container
  where the agent has no file access, and connect over HTTP.
