# Contributing

Thank you for looking at `rocketchat-ghost`. This document covers how to set up
a development environment, understand the codebase, and submit changes.

## Prerequisites

- [Go](https://go.dev/) 1.25 or newer (see `go.mod`)
- `git`
- A Rocket.Chat workspace and a personal access token (for manual testing only;
  the unit tests run without network access)

## Getting started

```bash
git clone git@github.com:zelvinator/rocketchat-ghost.git
cd rocketchat-ghost
make build   # produces bin/rocketchat-ghost
make test    # runs go test ./...
```

### Enable the pre-commit hook

The repository ships a [pre-commit hook](hooks/pre-commit) that runs the same
checks as CI (gofmt, go vet, go test) before every commit. Enable it once
after cloning:

```bash
git config core.hooksPath hooks
```

To skip the hook for a single commit (e.g., committing docs only), use
`git commit --no-verify`.

### Project layout

| Path | Purpose |
| --- | --- |
| `cmd/rocketchat-ghost/` | Entrypoint: flag parsing, logging, signal handling, and the HTTP transport listener. |
| `internal/config/` | Environment-variable configuration (`ROCKETCHAT_*`). |
| `internal/mcpserver/` | MCP server core: tool registration, request dispatch, Rocket.Chat REST client, and per-tool logic. |

There are no public Go APIs — everything lives under `internal/`, so the
stable contract for users is the CLI interface and the MCP tool surface
documented in `README.md`.

## Testing

CI runs `go vet`, `gofmt -l .` (must be empty), `go test -race ./...`, and a
build. Before pushing, run the same checks locally:

```bash
go vet ./...
gofmt -l .   # prints nothing when everything is formatted
go test -race ./...
```

Useful targets:

| Command | What it does |
| --- | --- |
| `make test` | `go test ./...` (no race detector) |
| `make vet` | `go vet ./...` |
| `make fmt` | `go fmt ./...` |
| `make run` | Run the server over stdio |
| `make run-http` | Run the server over HTTP on `:8080` |

The CI workflow lives at `.github/workflows/ci.yml` and runs on a
self-hosted k8s runner. The release workflow (`.github/workflows/release.yml`)
builds cross-platform archives and publishes a GitHub release whenever a
`v*` tag is pushed.

## Submitting changes

1. Create a branch from `main`:
   ```bash
   git checkout -b feat/my-change
   ```
   Branch prefixes: `feat/`, `fix/`, `docs/`, `refactor/`, `ci/`, `chore/`.
2. Make your changes. Keep PRs focused — one logical change per PR.
3. Run the checks listed above.
4. Commit using [Conventional Commits](https://www.conventionalcommits.org/):
   - `feat: add pagination to rocketchat_search_messages`
   - `fix: honor Retry-After on 429 responses`
   - `docs: document the HTTP transport endpoints`
5. Push and open a pull request against `main`.

## Adding a tool

If you are adding a new Rocket.Chat tool:

1. Implement the handler in `internal/mcpserver/` (see `channels.go`,
   `dms.go`, `messages.go` for existing patterns).
2. Register it in `internal/mcpserver/tools.go`.
3. Add table-driven tests next to the implementation.
4. Document the tool in the `Tools` and `Tool reference` sections of
   `README.md`.

## Questions

Open an issue on the repository. Include the MCP client you are using, the
server version (`rocketchat-ghost -version`), and any error output.
