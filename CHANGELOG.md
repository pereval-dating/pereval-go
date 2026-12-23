# Changelog

## 2.0.0

- Use Partner API 2.0.0 and the `/v2/` REST namespace.
- Support local identifiers and updated member, moderation and messaging operations.

## 1.2.0 — 2026-12-14

- Cover all 53 operations in Partner API 1.3.0.
- Add integration settings, directional chat capabilities, chat attachments, replies and message likes, reviewed profile videos and anonymous MCP demo calls.

## 1.1.0 — 2026-12-04

- Add WrapHTTP, composable middleware, RoundTripFunc, LoggerFunc and slog integration for API and photo requests.
- Preserve existing constructors, Config fields and the Go 1.23 minimum.

## 1.0.0 — 2026-12-04

First public release of the Pereval Go SDK for partner API protocol 1.0.1.

- Sync profiles, browse the feed, exchange likes and messages, and manage matches.
- Verify signed webhooks or poll for events using a cursor.
- Access photo checks, moderation, commerce, health checks, languages and MCP.
- Run offline examples for discovery, messaging, polling and webhooks.

Requires Go 1.23 or later.
