# Pereval Go SDK

Build a dating network integration with the [Pereval partner API](https://pereval.dating/en/docs/).
The SDK covers the 39 HTTP operations in protocol 1.0.1 and the authenticated photo route.
It handles HTTP requests, webhook verification and response decoding. Your application owns consent, storage, retries and scheduling.

## Get started

Install the SDK with Go 1.23 or later.

```sh
go get github.com/pereval-dating/pereval-go@v1.0.0
```

Import the module as `pereval`. For production, use the latest stable Go release.
See the [Go API reference](https://pkg.go.dev/github.com/pereval-dating/pereval-go) for all services and types.

Keep the partner key on your server. Pass the API origin without a version suffix.

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    "github.com/pereval-dating/pereval-go"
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
