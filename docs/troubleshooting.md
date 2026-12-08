# Troubleshooting

Work through these in order. Find the message that matches your problem.

## `ROCKETCHAT_USER_ID and ROCKETCHAT_AUTH_TOKEN are required`

The client started the server without credentials. The `env` block must name
both variables. Each value must be non-empty. Then restart the client.
The server reads these variables once at start-up.

The `ping` tool still works without credentials. This shows that the client
reached the server. The problem is configuration, not the binary.

## The server does not appear, or lists no tools

The client could not start the binary.

- The `command` value must hold the full path that the installer printed in
  [step 2 of the quickstart](../README.md#2-install).
- The file must be executable. Run `ls -l /path/to/rocketchat-mcp` to see the
  mode. If the file is not executable, run
  `chmod +x /path/to/rocketchat-mcp`.
- On macOS, Gatekeeper may block a binary that you downloaded in a browser.
  Remove the attribute with
  `xattr -d com.apple.quarantine /path/to/rocketchat-mcp`.
- Restart the client. Claude Desktop does not reload the configuration file.

## `ROCKETCHAT_URL: unsupported scheme`

The URL has no scheme. Write `https://chat.example.com`, not
`chat.example.com`.

## `ROCKETCHAT_URL: missing host`

The URL has no host name. Write `https://chat.example.com`, not `https://`.

## `rocketchat: HTTP 401`

The token or the user ID is wrong. The pair must match. A token from one account
does not work with the user ID of another. Create a new token. Copy both
values from the same screen.

## A tool call fails with `rocketchat: rate limit reached`

Rocket.Chat limited the request. By default, the server makes five attempts
within 60 seconds. The error reports the wait time. Wait, then try again.

## The server rejects a time argument

Use RFC 3339, for example `2026-11-08T15:00:00Z`, or `YYYY-MM-DD`. The `after`
value must be earlier than the `before` value.

## The server prints nothing when you run it in a terminal

That behavior is normal. In `stdio` mode, the server waits for a client to send
requests over standard input. It logs one line, `serving MCP over stdio`. Then
it waits. Press Ctrl+C to stop it. To see it answer, connect it to a client
instead.

## You want to see what the server does

Add `-log-level debug` to the command. The server writes logs to standard error.
Your MCP client usually captures that output.
