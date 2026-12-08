# Tools

The server provides six tools. No tool changes Rocket.Chat state.

- `ping` — health probe. Returns `{ "status": "pong" }`. Works without credentials.
- `rocketchat_me` — return the user that owns the configured credentials. Use it to test the token.
- `rocketchat_list_channels` — list public channels, and private groups when you set `include_private`. Sorted by name. Capped at 100 rooms.
- `rocketchat_list_dms` — list direct message rooms, most recent first. Capped at 100 rooms.
- `rocketchat_list_messages` — read messages from a channel, private group, or direct message, newest first. Supports an exclusive time range and cursor pagination.
- `rocketchat_search_messages` — search messages in one room with Rocket.Chat search filters. Paginates with `offset` and `next_offset`.

Use `rocketchat_list_channels` or `rocketchat_list_dms` first. Then pass the
room ID to `rocketchat_list_messages` or `rocketchat_search_messages`.

## `rocketchat_me`

Takes no arguments. Returns `id`, `username`, and, when the workspace provides
them, `name` and `status`.

## `rocketchat_list_channels`

- `limit` (int, default 50) — maximum number of rooms to return. Capped at 100.
- `include_private` (bool, default false) — when true, also list private groups.

Returns a `channels` array. Each entry has `id`, `name`, `type` (`channel` or
`group`), `messages`, and `users`. When the workspace provides them, the entry
also has `read_only`, `created_at`, `updated_at`, and `last_message_at` in
RFC 3339 format.

## `rocketchat_list_dms`

- `limit` (int, default 50) — maximum number of direct message rooms. Capped at 100.

Returns a `dms` array sorted by the time of the most recent message. Each entry
has `id`, `name` (comma-separated participant usernames), `usernames`,
`messages`, and `users`. When the workspace provides them, the entry also has
`created_at`, `updated_at`, and `last_message_at`.

## `rocketchat_list_messages`

- `room_id` (string, required) — room ID from `rocketchat_list_channels` or `rocketchat_list_dms`.
- `limit` (int) — page size. Default 50, capped at 100.
- `before` (string) — exclusive RFC 3339 upper bound. Pass `next_before` from the previous response to page back in time.
- `after` (string) — exclusive RFC 3339 lower bound.

Returns a `messages` array. Each entry has `id`, `author`, `text`, `timestamp`,
and, when present, `attachments`. When the workspace provides it, the entry also
has `author_name`. The response also has `has_more` and, when true,
`next_before` for the next page. `after` must be earlier than `before`.

Both time arguments also accept `YYYY-MM-DD`.

An attachment can have `title`, `title_link`, `text`, `image_url`, `thumb_url`,
`audio_url`, `video_url`, and `fields`. Each field has a `title` and a `value`.

## `rocketchat_search_messages`

- `room_id` (string, required) — room ID from `rocketchat_list_channels` or `rocketchat_list_dms`.
- `query` (string) — search text. Supports `from:<username>`, `mention:<username>`, `before:DD/MM/YYYY`, `after:DD/MM/YYYY`, `on:DD/MM/YYYY`, `has:star`, `has:url`, `is:pinned`, and `order:asc|desc`. Quote a phrase to match it whole.
- `author` (string) — only messages from this username. Shorthand for `from:<username>`. Do not also put a `from:` filter in `query`.
- `limit` (int) — page size. Default 50, capped at 100.
- `offset` (int) — results to skip. Pass `next_offset` from the previous response.

Set `query` or `author`. If you set both, the server combines them.

Returns a `messages` array with the same fields as `rocketchat_list_messages`.
The response also has `has_more` and, when true, `next_offset` for the next
page.
