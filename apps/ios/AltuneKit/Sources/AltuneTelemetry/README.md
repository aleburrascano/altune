`AltuneTelemetry` owns which events and errors the app reports to the server, and how they survive a slow or lost connection.

It is the Swift port of `apps/web/src/shared/telemetry`, with the same endpoints and payload keys. Discovery events (`results_shown` and the other search types) go to `POST /v1/discovery/events`; every other type (`screen_view`, `client_error`, ...) goes to `POST /v1/telemetry/events` (`EventType.path`). `session_id` is in every payload, `correlation_id` is lifted to the top level of an operational event, and a repeated client error carries `suppressed_repeats`. The server decides what an event means. `EventType` and the `ClientEvent.build<Name>` builders are generated from `spec/events/catalog.json` into the `Core/*.generated.swift` files, one per type and one `ClientEvent+<Channel>` file per channel, so each stays inside SwiftLint's limits (`node scripts/spec/genspec.mjs`); build an event with its builder, never by hand: `ClientEvent`'s initializer is internal to this module, so no other module can construct one.

- `Core/`: plain values and rules (`EventType`, `ClientEvent`, `WireEvent`, `OutboxRules`, `SendRetry`, `ClientErrors`, `Impressions`, `SessionRules`). Imports only `AltuneShared` and Foundation.
- `Ports/`: `EventSender`, `OutboxStore`, `TelemetryEntropy` and `TelemetryLog`.
- `Shell/`: `Telemetry` is what the app holds. Behind it the outbox (50 events, at most 20 of them `client_error` or `download_ui`; batches of 5 sent together; one second after the first event; backoff of 1 to 2 seconds doubling to 5 minutes) and the client error reporter (the same error inside a minute is sent once and counted). Time and sleeping come from `WallClock`.
- `Adapters/`: `OpenAPIEventSender` (the only part that knows the generated client), `FileOutboxStore` (JSON in Application Support, entries it cannot read are skipped) and `LiveTelemetry.make`.

## How the app uses it

- Build one with `LiveTelemetry.make`, passing the bundle version as `appVersion` and a `TelemetryHost` whose store is `try FileOutboxStore.inApplicationSupport()`.
- Call `flush()` when the scene phase changes to the background (inside a background task, so the send can finish) and when it comes back.
- Call `setOwner(userID)` as soon as the signed-in user is known, and `signOut()` when they leave: sign-out clears the outbox, here and on disk, and starts a new session.
- Send anything but a catalog `Screen` to `recordScreenView`: the case carries its route pattern (`/track/:provider/:externalId`), so an address with ids or the search text has no way in.

Held to `spec/cases/telemetry/*.json`, which the web tests run too; change a rule there first. The sender reports the server's own status (`SendFailure`), not `RequestFailure`, because `FailureKind` folds 403 into `unauthorized` and 504 into a timeout, and the rule needs them apart (403 is dropped, 504 is kept). The fakes and the `OutboxStoreContract` suite are in `AltuneTelemetryTesting`.

## Must not

- Send from a screen: a screen calls `Telemetry` and records; the outbox sends.
- Keep a token in the outbox or the file: the sender asks for it when it sends.
- Throw into the app when telemetry fails: a failed send is logged and queued.
- Read the bundle, the clock or the device: the version, `WallClock` and the store come in.
