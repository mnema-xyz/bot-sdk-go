# Changelog

All notable changes to `github.com/mnema-xyz/bot-sdk-go`. Versions follow
[semver](https://semver.org).

## 0.7.0 (2026-12-25)

- A resume address that accepts the socket and never sends HELLO is dropped. The next attempt uses the ordinary gateway address and resumes the session.
- A `GET /gateway` address this client will not dial ends `Run` with `ErrRefusedGateway`. A 5xx answer or a network error is still retried.
- An activity name or state is sent as at most 64 characters, which is what the server keeps. A gateway frame that is still larger than 4096 bytes ends `Run` with `ErrFrameTooLarge` instead of reconnecting with the same payload.
- `Run` returns as soon as its context ends while the gateway has accepted the socket and not yet sent HELLO, instead of waiting out the 30 second hello timeout.
- `DownloadOptions.Timeout`, when set, is the deadline for the whole download and replaces `HTTPClient.Timeout` for that call.
- `New` and `SetPresence` keep their own copy of the presence and its activity, so changing the caller's struct afterwards does not race the gateway.
- `SetPresence` during a resume returns at once and holds the status until the session is authenticated. An op 3 sent while the server has no session is closed with `4003`.
- `Run` clears its session when it returns, so the next `Run` identifies. Events from between the two calls are not replayed. A resume stays inside one `Run`.
- `Upload.LifetimeSeconds` sends `lifetime_seconds`, the same lifetime `MessageCreate` already had. `0` sends none.
- A `Retry-After` HTTP date is honored. A number of seconds, and `retry_after` in the body, still win as before.
- A download's last `429` pauses its bucket, as other REST calls already did, so later calls wait instead of repeating the request. A wait over `MaxRetryAfter` is still not stored.
- `New` and `NewREST` trim space, tab and newlines around the token, which an environment file often leaves. A character that cannot be sent in an `Authorization` header is refused, and that error does not contain the token.
- Component, modal and manifest checks now refuse what the server refuses: a string select whose `min_values` or `max_values` exceeds its options, more default options than `max_values`, a text input value longer than its `max_length`, a homepage without a host or with credentials, a command without a description, and a command name used twice.
- An empty `DirectMentions` list stays empty when a message is stored and read back. A missing field still means an older server.
- `Message`, `Channel`, `Attachment` and `Embed` keep fields Talk sends and the SDK used to drop: `ReplyTo`, `DirectMentions`, forum `Title`, `Tags`, `IsLocked`, `IsResolved` and `LastActivityAt`, picture `Width` and `Height` (0 when the server did not measure them, so two copies still compare equal), channel `UserLimit`, `AutoDeleteHours`, `AutoDeleteScope`, `AutoDeleteFollowsDefault`, `IsLobby` and `IsStage`, and embed `TalkID` and `Call`.
- The README configuration section names `AllowInsecure` and `AllowForeignGateway`.

## 0.6.2 (2026-12-18)

- Security: the bot token no longer prints through `fmt` (`%v`, `%+v`, `%#v`) or `slog` for `Options`, `*REST` and `*Client`; it shows as `[redacted]`.
- Security: the release workflow runs the tests in a read-only job; the job with `contents: write` runs no project code.

## 0.6.1 (2026-12-18)

- Security: with `Options.AllowForeignGateway`, the foreign address `GET /gateway` answers must still be a `wss://` address (`ws://` only for a loopback host or with `Options.AllowInsecure`) with a host; it is refused otherwise instead of receiving the bot token in clear text.

## 0.6.0 (2026-12-17)

- Behaviour change: an explicit `Options.GatewayURL` must be a `wss://` address (`ws://` only for a loopback host or with `Options.AllowInsecure`), as for `BaseURL` and the JS SDK; `New` returns an error otherwise.
- Security: caller-supplied IDs `.` and `..` are percent-encoded in REST paths (including `DownloadAttachment`), so they cannot turn into dot segments that address another route.

## 0.5.0 (2026-12-17)

- Security: the address `GET /gateway` answers is dialled only when it is an absolute `ws`/`wss` address of the host and port of `BaseURL`; otherwise the connection fails instead of sending the bot token elsewhere. `Options.AllowForeignGateway` opts out.
- A plain `http://` `BaseURL` is refused for hosts that are not loopback unless `Options.AllowInsecure` is set.
- `.gitignore` covers `.env` files and key material.

## 0.4.2 (2026-12-14)

- The minimum Go version is now 1.26.12 (was 1.26.0): earlier releases carry GO-2026-7052 (excessive CPU in `net/http/httputil` `ReverseProxy` when forwarding many trailers), which `govulncheck` reaches through the HTTP/2 client paths of `REST.DownloadAttachment` and uploads. Go 1.27 users need 1.27.5 or newer. The `toolchain` line is dropped from `go.mod`.
- `golang.org/x/net` is bumped to v0.64.0, which fixes the same vulnerability.

## 0.4.1 (2026-12-03)

- The heartbeat interval from HELLO is clamped to between 1 second and 5 minutes, so a server that says `1` cannot make the client beat in a tight loop and one that says a day cannot leave a dead connection undetected.
- `gorilla/websocket` is pinned to upstream commit `d67f418`, which derives the client mask key from `crypto/rand` (GO-2026-6278). No tagged release carries the fix yet. `golang.org/x/net` is bumped to latest.

## 0.4.0 (2026-11-20)

- The gateway resumes at READY's `resume_gateway_url` only when it names the host and port of the address the session connected to (or is relative), and then uses only its path and query on that address's scheme. Any other resume address, an unparsable one, or one with a `..` path segment falls back to the address the session connected to.
- The default REST client no longer follows redirects: a redirect answer fails the call with a `*RESTError` carrying its status. A client passed as `Options.HTTPClient` keeps its own redirect policy.
- Errors of failed REST requests and downloads name interaction and webhook routes with the token replaced by `:token`, also in the wrapped `*url.Error`. Routes under `/webhooks/{id}/{token}` (none in the SDK yet) share one rate-limit bucket per route, as interaction routes do.

## 0.3.0 (2026-11-19)

- Added `REST.DownloadAttachment` (`GET /media/{id}`) with `DownloadOptions{MaxBytes, Timeout}`: a size over `MaxBytes` fails with `*MaxBytesError` before or while reading, redirects are not followed, and a `404` matches `ErrNotFound`.
- Added `ErrNotFound`: `errors.Is(err, ErrNotFound)` is true for every REST `404`.
- Added the documented `Filename`, `ContentType` and `Size` fields to `Attachment`.
- Docs describe the API's own JSON, codes and permission bits without comparisons to other products.

## 0.2.0 (2026-11-15)

- Added `default_member_permissions` to `CommandInput` with support for `Permission` bitmasks, integer values, and permission names.
- Added `HasPermission` on `Interaction` and `InteractionMember` to evaluate member permissions against `Permission` bit flags.
- Added typed `Permission` constants for all Mnema Talk permissions.
- Documentation updates and removed legacy phrases from README.

## 0.1.0 (2026-11-14)

The first tagged version; it is the Go SDK of Mnema Talk 3.1.x in its own
repository with its history, under the MIT license (earlier copies in the
mnema-talk repository were AGPL-3.0-only), and the module path is now
github.com/mnema-xyz/bot-sdk-go.
