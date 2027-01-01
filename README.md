# Pereval Go SDK

[![Version](https://img.shields.io/github/v/tag/pereval-dating/pereval-go?sort=semver)](https://pkg.go.dev/github.com/pereval-dating/pereval-go/v2)
[![Tests](https://github.com/pereval-dating/pereval-go/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/pereval-dating/pereval-go/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](https://github.com/pereval-dating/pereval-go/blob/main/LICENSE)
[API documentation](https://pereval.dating/en/docs/) · [API reference](https://pereval.dating/en/docs/reference/)

Build a dating network integration with the [Pereval partner API](https://pereval.dating/en/docs/).
It handles HTTP requests, webhook verification and response decoding. Your application owns consent, storage, retries and scheduling.

The SDK covers **92 of 93 HTTP operations** in the [API specification](https://pereval.dating/openapi.yaml), including the optional commerce pilot. Use a standard MCP client for the separate [interactive playground](https://pereval.dating/en/docs/agent-kit/#mcp-playground). Check capabilities with your sandbox key before enabling optional features.

## Separate MCP credentials in SDK 2.6.0

[Issue an MCP key](https://pereval.dating/en/docs/agent-kit/#mcp-setup) for the
selected TEST or LIVE connection. Give the agent only `PEREVAL_MCP_KEY`.
Use `Config.MCPKey` to call `/mcp` without a REST key. The public demo
sends neither credential.

When upgrading from 2.5.0, keep `PEREVAL_API_KEY` and your webhook secret in the REST application.
If an agent previously had this key, rotate it in the application and revoke
the old key. The SDK fails locally if the required key is missing and never
retries a rejected MCP call with a REST key.

```go
client := pereval.NewClient(pereval.Config{
    BaseURL: "https://api.pereval.dating",
    MCPKey: os.Getenv("PEREVAL_MCP_KEY"),
})
var result map[string]any
err := client.MCP.Call(ctx, "tools/list", nil, &result)
```

`Enabled()` checks the REST configuration. It returns false for a client with only an MCP key.

Check `tools/list` for this connection. The default LIVE tools are
`capabilities` and `list_languages`. Diagnostics, aggregate analytics and
platform settings require additional grants. Member data, actions, events and commerce
are available over MCP only in TEST. Keep actual user operations in the
application's REST client. Before a test write, call the `capabilities` tool
and require `structuredContent.mode` to equal `sandbox`. Stop on any error,
including `isError: true` in a successful HTTP response.

## Get started

Install the SDK with Go 1.23 or later.

```sh
go get github.com/pereval-dating/pereval-go/v2@v2.6.0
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
| Commerce | Request quotes, place orders, send and resolve paid superlikes |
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


## New in API 2.5.0

### Profile checks and owner advice

`client.Members.Status(ctx, localID)` returns optional `cover_advice`. A suggestion can accompany a visible, approved profile. Show it only to its owner after matching both the URL and the **one-based** position against the submitted photos. Exclude videos when counting. An absent, unknown or malformed suggestion needs no action. The same four codes can also occur in an actual `member.rejected` event, whose data can be read as `pereval.MemberRejected`. Check the current moderation decision before acting.

| Code | Suggested change |
| --- | --- |
| `cover_no_face` | Choose a visible face. |
| `cover_multiple_faces` | Choose a photo of one person. |
| `cover_too_small` | Try a closer portrait. |
| `cover_invalid` | Replace the file with a valid still photo. |

Read `photo_verified` for the overall mark. If present, `verification_source` identifies an accepted platform claim (`partner`) or a check by Pereval (`pereval`). Treat a missing source as unknown. The legacy `verified_by` field can only say `partner` and cannot reliably identify the source on older servers. For individual selfie matches use `verified_photo_indexes`, **zero-based** in the visible photos. These indexes can exist without an overall mark.

### Audience requirements

Keep current rules unless an operator explicitly requests a change. Check `attribute_audience` and `photo_proof` in capabilities before changing source requirements. Choose a separate rule for each criterion.

| Criterion | Requirement |
| --- | --- |
| `"verified_photo": true` | A current profile mark from either source. |
| `"photo_proof": "pereval"` | A current Pereval mark and at least one visible photo matched by Pereval. |
| `"photo_proof": "pereval_cover"` | A selfie match for the first visible photo, even if the overall check is incomplete. |

Read the current revision, preserve unrelated rules and include both `Confirm: true` and `ConfirmPhotoProof: true` when either the existing or replacement rules contain `photo_proof`. This applies to removal as well. The SDK never confirms automatically. An older client can receive HTTP 422 when replacing these rules. On HTTP 409, read the current revision and review the changes again.

For example, `{"mode":"strict","until":"match","photo_proof":"pereval_cover"}` requires the first visible photo to match a selfie. Both sides must satisfy the other side’s rules. New restrictions may withdraw pending likes. This example leaves existing matches open. Longer requirements may pause a conversation when both integrations support pauses. Preserve existing pause settings and check for pending mapping review before saving.

To correct photos alone, use PATCH. A full PUT must include existing videos to keep them. A new file at the same URL can invalidate a prior check. Re-read status while the new review is pending.

### Video playback

Use `ctx := pereval.WithProfileVideoPlayback(parent, true)` or pass `false` for a photo-only viewer. Only `Feed.List`, `Attributes.Feed`, `Likes.List`, `Likes.Page`, `Likes.IncomingPage` and `Likes.Incoming` send `X-Profile-Video-Playback`. This declaration is for aggregate comparisons. It grants no upload rights and counts no plays. Omit it when support is unknown.

For TEST MCP calls, provide the boolean `profile_video_playback` in the arguments of `get_feed`, `list_likes` or `get_incoming_like` if known. This is separate from the SDK's HTTP declaration. Check `isError` on the tool result before reading `structuredContent`.

[Run the sandbox example](examples/quality/main.go) with `PEREVAL_API_KEY`, `PEREVAL_ORIGIN` and `PEREVAL_LOCAL_ID`. Optionally set `PEREVAL_SUBMITTED_PHOTOS` to a JSON array of the current photo URLs in upload order. Reading the feed may consume quota. The example never changes settings or sends a reaction.

## API 2.4.0 features

See the [example](examples/actions/main.go) for a country search and per-member reaction settings. Check the capabilities of the partner key on every serving replica before enabling new options. Older servers can ignore new fields.

- With `world_countries`, use `scope=world` and `countries` (for example, DE and FR) on either feed. Start with a new cursor when changing or clearing the search. With `audience_geography`, a rule can check the visitor's `countries`, the owner's `member_countries`, or `same_country` (false requires different known countries). Combine separate rules to restrict both sides.
- The legacy feed filter `intent` has been removed. A nonempty value fails locally. Use `conditions` on the attribute feed for search. Profile `intents` remain display badges.
- With `pair_actions`, configure platform defaults via integration updates. Within `likes` and `superlikes`, `enabled` controls receiving and `send_enabled` controls sending. Read `Actions.GetMember` and replace overrides with `Actions.SetMember` using the returned network ID and revision. An empty actions object resets overrides. Re-read after a conflict.
- Check `actions.like.enabled` and `actions.superlike.enabled` independently on fresh profiles. Availability does not imply a sufficient balance. Before attaching a note, inspect `message_visibility`. For guaranteed timing send `require_message_visibility` with `before_match` or `after_match`. On 422 `action_unavailable`, refresh the card. Never silently weaken the requirement or change the reaction.

Use `Likes.IncomingPage(ctx, localID, limit, cursor)` to read typed incoming profiles with `From.Actions`. Always refresh before display. For the next country search page pass only the cursor and optional limit to retain all filters.

### Server-side paid superlikes

With `commerce_superlikes` and a spending key, use `Commerce.SendSuperlike` with `super: true` and a durable, unique action reference. Reuse it only for the identical request. Never fall back to ordinary likes. For an uncertain result, stop sending and call `Commerce.ResolveSuperlike` with that reference. This finalizes the operation. An absent send becomes permanently cancelled and late delivery is blocked. Settle the reservation once on `applied`, even when `matched` is false. Release it only on confirmed `cancelled`. If resolution fails or the response is invalid, keep the reservation and retry resolution with the same reference. Never resolve a legacy like.

## API 2.3.0 features

Try the [attribute feed example](examples/attributes/main.go) with a sandbox API origin in `PEREVAL_ORIGIN`, a test key in `PEREVAL_API_KEY` and an existing local member ID in `PEREVAL_LOCAL_ID`. It prints the catalog revision and number of profiles. Requesting a feed may use the sandbox quota.

The base `protocol_version` remains `2.0.0`. Check capabilities per key. A platform without extra fields can keep using the ordinary feed.

- With `gender_preferences`, include `updated_at` when changing `preferred_genders`. Omitting the list on an update preserves the existing choice.
- With `profile_attributes`, publish a catalog before submitting answers. Use `attribute_mappings` for explicitly reviewed conversions and `attribute_search` for search conditions. A display label alone never establishes a match.
- With `attribute_audience`, partner and member restrictions both apply. Conditions on unknown values must use `unknown: "exclude"`. Disable liking for cards with `can_like: false`. Never retry by silently dropping a restriction.
- With `partner_exchange`, both sides must allow exchange. Review the impact before confirming closures. Process `like.withdrawn` and `match.closed` even if your local cache still shows the pair.
- For replacement writes, fetch the revision, edit the complete set and send it back. On HTTP 409, re-read and resolve the conflict. On 503 `not_ready`, wait before retrying. Keep the same `operation_id` for retries of one reaction and retrieve its receipt after a timeout.

Pass a context first. Use an empty string for an optional partner ID or feed request reference. Use non-nil empty slices for explicit empty lists.

| Client method | HTTP operation |
| --- | --- |
| `Attributes.Definitions(ctx)` | `GET /v2/integration/attribute-definitions` |
| `Attributes.Catalogs(ctx, partnerID)` | `GET /v2/integration/attribute-catalogs` |
| `Attributes.GetCatalog(ctx)` | `GET /v2/integration/attributes` |
| `Attributes.SetCatalog(ctx, input)` | `PUT /v2/integration/attributes` |
| `Attributes.GetMappings(ctx)` | `GET /v2/integration/attribute-mappings` |
| `Attributes.SetMappings(ctx, input)` | `PUT /v2/integration/attribute-mappings` |
| `Attributes.Preview(ctx, input)` | `POST /v2/integration/attribute-mappings/preview` |
| `Attributes.GetAnswers(ctx, localID)` | `GET /v2/members/{local_id}/attributes` |
| `Attributes.SetAnswers(ctx, localID, input)` | `PUT /v2/members/{local_id}/attributes` |
| `Attributes.Feed(ctx, localID, input, requestRef)` | `POST /v2/members/{local_id}/attribute-feed` |
| `Audience.GetPartner(ctx)` | `GET /v2/integration/audience` |
| `Audience.SetPartner(ctx, input)` | `PUT /v2/integration/audience` |
| `Audience.GetMember(ctx, localID)` | `GET /v2/members/{local_id}/audience` |
| `Audience.SetMember(ctx, localID, input)` | `PUT /v2/members/{local_id}/audience` |
| `Exchange.Get(ctx)` | `GET /v2/integration/exchange` |
| `Exchange.Set(ctx, input)` | `PUT /v2/integration/exchange` |
| `Reactions.Submit(ctx, input)` | `POST /v2/reaction-operations` |
| `Reactions.Receipt(ctx, id)` | `GET /v2/reaction-operations/{id}` |
| `Members.Summaries(ctx, filters)` | `GET /v2/members` |
| `Members.Status(ctx, localID)` | `GET /v2/members/{local_id}/status` |
| `Members.Counters(ctx, localID)` | `GET /v2/members/{local_id}/counters` |
| `Likes.Incoming(ctx, localID, networkID)` | `GET /v2/members/{local_id}/likes/{network_id}` |
| `Matches.Get(ctx, matchID, localID)` | `GET /v2/matches/{match_id}` |
| `Photos.Dispute(ctx, id)` | `POST /v2/photo-checks/{id}/dispute` |

Use `Likes.Page`, `Matches.Page` and `Messages.Page` with query parameters to keep the full response, including pagination cursors. Use `Members.RemoveWithOptions` for guarded member removal, `Likes.WithdrawWithOptions` and `Likes.UndoDislikeWithOptions` for `include=profile`, `Likes.DislikePartial` for per-item results and `Photos.BrowseSize` for image sizes.

### Guarded deletion and return

Use `Members.RemoveWithOptions` with `reason`, `network_id` and `requested_at`. Keep those values stable across retries. The SDK maps the HTTP 204 headers to `ignored: true` if a guard failed, or `deletion_id` if deletion succeeded. Custom transports must preserve response headers. Save the deletion ID. It can also be available on a `member_deleted` error as `Error.DeletionID`.

Only send `recreate: true` with that ID after the member has explicitly chosen to register again. A successful upsert with `resume_required: true` still leaves the profile hidden. Check each batch item separately. Use the returned `photo_paths` only for the authorized viewer.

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
