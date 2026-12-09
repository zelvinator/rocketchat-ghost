# Hardening

The quickstart stores the token in plain text in the client config (for
example `~/.claude.json`). Any process that runs as your user can read it.
This includes AI agents. An agent with shell or file access can `cat` the
config and use the token outside the read-only scope of this server. If
your agent runs code or has unrestricted file access, move the token out of
the client config with one of the options below.

Both options work the same way. The credential lives in a separate file.
The client config references only the path to that file, not the content.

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

4. Add the server to your client with the HTTP URL. The client config
   contains no credentials:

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
# ~/.local/bin/rocketchat-mcp-wrapper: chmod 700
set -a
. ~/.config/rocketchat-mcp/env
set +a
exec ~/.local/bin/rocketchat-mcp
```

## Residual risk

Neither option stops an agent with unrestricted file access from reading
the credential file. Any process that runs as your user can read
`~/.config/rocketchat-mcp/env`. These options remove the risk that the
agent reads the token by accident from the client config on every start.
To limit the damage if an agent reads the credential anyway:

- This server calls only read-only API methods. But the token itself has
  full account permissions. The MCP server does not restrict it.
- For stronger isolation, run the MCP server on a separate host or
  container. The agent must have no file access to that host. Connect over
  HTTP.
