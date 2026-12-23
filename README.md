# Pereval Go SDK

[![Version](https://img.shields.io/github/v/tag/pereval-dating/pereval-go?sort=semver)](https://pkg.go.dev/github.com/pereval-dating/pereval-go/v2)
[![Tests](https://github.com/pereval-dating/pereval-go/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/pereval-dating/pereval-go/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](https://github.com/pereval-dating/pereval-go/blob/main/LICENSE)
[API documentation](https://pereval.dating/en/docs/) · [API reference](https://pereval.dating/en/docs/reference/)

Build a dating network integration with the [Pereval partner API](https://pereval.dating/en/docs/).
The SDK covers HTTP operations in protocol 2.0.0.
It handles HTTP requests, webhook verification and response decoding. Your application owns consent, storage, retries and scheduling.

## Get started

Install the SDK with Go 1.23 or later.

```sh
go get github.com/pereval-dating/pereval-go/v2@v2.0.0
```

Import the module as `pereval`. For production, use the latest stable Go release.
See the [Go API reference](https://pkg.go.dev/github.com/pereval-dating/pereval-go/v2) for all services and types.

Keep the partner key on your server. Pass the API origin without a version suffix.

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    "github.com/pereval-dating/pereval-go/v2"
)

func main() {
    client, err := pereval.New("https://api.pereval.dating", os.Getenv("PEREVAL_API_KEY"))
    if err != nil { log.Fatal(err) }
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    caps, err := client.Capabilities.Get(ctx)
    if err != nil { log.Fatal(err) }
    if caps.Mode != "sandbox" { log.Fatal("expected a sandbox key") }
    fmt.Println(caps.ProtocolVersion, caps.Mode)
}
```

## Run the examples

From a checkout, each command uses local fixtures by default. No account is required.

| Command | What it demonstrates |
| --- | --- |
| [`go run ./examples/quickstart`](examples/quickstart/main.go) | Check the protocol version and key mode. Add `-sandbox` to make one read-only API call with `PEREVAL_API_KEY`. |
| [`go run ./examples/messaging`](examples/messaging/main.go) | Send a message after a mutual like. |
| [`go run ./examples/webhook`](examples/webhook/main.go) | Verify the original request body and handle duplicate deliveries. |
| [`go run ./examples/polling`](examples/polling/main.go) | Process a page before advancing its cursor. |

## Choose a service

| Client field | Use |
| --- | --- |
| Capabilities, Languages, Health | Discover available features and languages, check readiness |
| Members, Feed, Photos | Sync profiles, fetch candidates and photos, track photo checks |
| Likes, Matches, Messages | Record reactions, manage matches and exchange messages |
| Moderation | Block or report a member |
| Webhooks, Events | Receive signed notifications or poll for events |
| Commerce | Check availability, request quotes and place orders |
| MCP | Make JSON-RPC calls and inspect the tool result, including `isError` |

Use `go doc MembersService` or `go doc MessagesService.Send` to inspect signatures.
Configure HTTP, WebhookSecret and CommerceKey before sharing the client across goroutines.
Use `NewClient(Config{...})` only with prevalidated settings. It skips the HTTPS check.

- Use string external IDs for your members and network IDs for peers. Inspect each result of `Members.UpsertBatch` for errors.
- Choose one event delivery mechanism. Pass the raw body and `X-Network-Signature` to `Webhooks.Parse`. Acknowledge after durable storage. Polling with `Events.List` marks events delivered. Start at zero and commit `NextAfter` with the processed page. Deduplicate by event ID in both cases.
- Use `errors.As` with `*pereval.Error` for HTTP errors and `*pereval.RPCError` for JSON-RPC failures. The SDK does not schedule retries. Preserve action references, client message IDs and external order references when retrying the same operation.

See the [migration notes](CHANGELOG.md) and [development guide](CONTRIBUTING.md).

## License

[MIT](LICENSE)

## Transport and logging

Use an existing HTTP client via `Config.HTTP` or `client.HTTP`. To compose middleware, call
`client.HTTP = pereval.WrapHTTP(shared, pereval.SlogLogger(slog.Default()), identify)`
before sharing the SDK client. [Working example](examples/extensions/main.go).

The wrapper copies the client, reuses its pool and leaves closing idle connections to the owner.
Supply any concurrency-safe `http.RoundTripper` or use `RoundTripFunc`. Middleware wraps
the transport once, with the first layer outermost. Clone a request before changing headers.
SDK calls stop at redirects. Configure timeouts on the client or with context deadlines.

Use a custom `Logger`, `LoggerFunc`, or any slog handler. Logs contain method, status
(zero for transport failure), level and elapsed time to response headers. No URL, payload,
credential or error text is logged. The callback runs synchronously, so queue slow log writes.


## API 2.0.0

Check the platform’s integration settings with `client.Integration.Get(ctx)` and the viewer’s
directional chat capabilities with `client.Matches.Capabilities(ctx, matchID, viewer)` before enabling attachment controls.
Use `client.Messages.SendPhoto(ctx, matchID, input)` to send a chat photo, or the corresponding voice and video-note methods.
Reuse the sender’s `client_message_id` on retries. Message requests accept `reply_to`, and
history includes reaction and attachment metadata.

Profile video HEAD and GET are anonymous. For example, `client.Media.HeadVideo(ctx, asset, "")` reads asset headers.
Voice and video downloads accept an optional HTTP byte range. The public MCP demo call
`client.MCP.Demo(ctx, "tools/list", nil, &result)` never sends the partner key.

Download protected profile photos from your backend using the authorized viewer’s external
ID. Derive the photo key from the lowercase hexadecimal SHA-256 digest of the exact URL
in `photos[]`. See [the published OpenAPI contract](https://pereval.dating/openapi.yaml).
