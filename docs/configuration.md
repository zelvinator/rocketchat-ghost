# Configuration

The server reads these credential variables.

- `ROCKETCHAT_URL` (optional) — base URL of the workspace. Defaults to `http://localhost:3000`. Must use `http` or `https` and include a host.
- `ROCKETCHAT_USER_ID` (required) — ID of the user that owns the access token. Rocket.Chat shows it next to the token.
- `ROCKETCHAT_AUTH_TOKEN` (required) — Rocket.Chat personal access token.

The server starts without credentials so that `ping` stays usable during
configuration. Every other tool returns an error until you set both credential
variables.

The server reads these variables once at start-up. Restart your MCP client after
you change them.

## Tuning

- `ROCKETCHAT_MAX_CONCURRENCY` (default `4`) — maximum number of Rocket.Chat requests in flight at one time.
- `ROCKETCHAT_RETRY_BUDGET` (default `60s`) — time limit for one tool call, including retries.
- `ROCKETCHAT_MAX_ATTEMPTS` (default `5`) — maximum HTTP attempts for one request.
- `ROCKETCHAT_CACHE_TTL` (default `300s`) — lifetime of room metadata, room lists, and history pages with a `before` bound. Set to `0` to disable.
- `ROCKETCHAT_LIVE_TTL` (default `15s`) — lifetime of the newest history page and search results. Set to `0` to disable.
- `ROCKETCHAT_CACHE_MAX_BYTES` (default `64MiB`) — memory limit for the response cache. Accepts a byte count or a unit suffix such as `KB`, `MB`, `GB`, `KiB`, `MiB`, or `GiB`. Suffixes are 1024-based.

The `ROCKETCHAT_MAX_CONCURRENCY`, `ROCKETCHAT_RETRY_BUDGET`, and
`ROCKETCHAT_MAX_ATTEMPTS` values must be greater than zero. The cache values
must not be negative. A `ROCKETCHAT_CACHE_MAX_BYTES` value of `0` uses the
default of 64 MiB.

A starter file is in [`.env.example`](../.env.example) at the repository root.
The server does not read a `.env` file. Put the values in your MCP client
configuration, as [step 3 of the quickstart](../README.md#3-connect-your-client)
shows.

## Retries

One tool call has a retry budget. The default budget is 60 seconds. The server
retries a `429` response, a retryable `5xx` status, or a transport error. It
stops at `ROCKETCHAT_MAX_ATTEMPTS` or when the budget ends.

A `429` response with `Retry-After` pauses all Rocket.Chat requests in the
process. When the retries end, the error reports the wait time.

## Response cache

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

Run the server with `-transport http` to serve the MCP endpoint:

```sh
rocketchat-mcp -transport http -addr :8080
```

Endpoints:

- `POST /mcp` is the streamable HTTP MCP endpoint. It is stateless.
- `GET /healthz` returns `ok` followed by a newline, with
  `Content-Type: text/plain; charset=utf-8`.

Each request gets a temporary session. The server stores no per-client state.
It shuts down on `SIGINT` or `SIGTERM`. In-flight requests get ten
seconds to complete.

Send requests to `http://localhost:8080/mcp`.

The HTTP transport has no authentication of its own. It sends the configured
Rocket.Chat credentials with every request. Do not make the endpoint available
on untrusted networks.
