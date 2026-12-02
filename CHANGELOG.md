# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-11-08

### Added

- MCP server exposing read-only Rocket.Chat tools over `stdio` or streamable HTTP.
- Tools: `ping`, `rocketchat_me`, `rocketchat_list_channels`, `rocketchat_list_dms`,
  `rocketchat_list_messages`, `rocketchat_search_messages`.
- Cursor-paginated message history with time bounds.
- In-room search using Rocket.Chat's filter syntax (`from:`, `mention:`, `before:`,
  `after:`, `on:`, `has:star`, `has:url`, `is:pinned`, `order:asc|desc`).
- Retry with backoff on `429` responses, bounded at five seconds.
- Release pipeline building archives for `linux/amd64`, `linux/arm64`,
  `darwin/amd64`, `darwin/arm64`, and `windows/amd64`.
- `--doctor` flag validating configuration and Rocket.Chat connectivity,
  printing a ready-to-paste MCP client config on success.
- Pre-commit hook (`hooks/pre-commit`) running gofmt, go vet, and go test
  before every commit. Enable with `git config core.hooksPath hooks`.

[0.1.0]: https://github.com/zelvinator/rocketchat-ghost/releases/tag/v0.1.0
