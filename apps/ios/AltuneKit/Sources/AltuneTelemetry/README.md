`AltuneTelemetry` owns which events and errors the app reports to the server, and how they survive a slow or lost connection.

It is the Swift port of `apps/web/src/shared/telemetry`, with the same endpoints and payload keys. Discovery events (`results_shown` and the other search types) go to `POST /v1/discovery/events`; every other type (`screen_view`, `client_error`, ...) goes to `POST /v1/telemetry/events` (`EventType.path`). `session_id` is in every payload, `correlation_id` is lifted to the top level of an operational event, and a repeated client error carries `suppressed_repeats`. The server decides what an event means. `EventType` and the `ClientEvent.build<Name>` builders are generated from `spec/events/catalog.json` into the `Core/*.generated.swift` files, one per type and one `ClientEvent+<Channel>` file per channel, so each stays inside SwiftLint's limits (`node scripts/spec/genspec.mjs`); build an event with its builder, never by hand: `ClientEvent`'s initializer is internal to this module, so no other module can construct one.

- `Core/`: plain values and rules (`EventType`, `ClientEvent`, `WireEvent`, `OutboxRules`, `SendRetry`, `ClientErrors`, `Impressions`, `SessionRules`). Imports only `AltuneShared` and Foundation.
- `Ports/`: `EventSender`, `OutboxStore`, `TelemetryEntropy` and `TelemetryLog`.
- `Shell/`: `Telemetry` is what the app holds. Behind it the outbox (the limits are in `OutboxLimits`, held to `spec/cases/telemetry/outbox.json`: a cap on events and on the diagnostic ones, batches sent together, a flush window after the first event, a backoff doubling to 5 minutes; the file is written at most once a second and when a pass, a flush or the dispose ends) and the client error reporter (the same error inside a minute is sent once and counted). Dates and sleeping come from `WallClock`; every duration (the retry gate, the save window, the error window, a session's quiet gap and a journey's `elapsed_ms`) comes from `MonotonicClock` in `AltuneShared`.
- An event whose session marker is `none`, a `screen_view` of a signed-out screen, and an `either` event while nobody is signed in are open: the outbox keeps them with no owner, sends them to `POST /v1/public/telemetry/events` with no token and no `session_id` (`OpenEventPoster`), and keeps them when the owner changes or the person signs out.
- Journeys: `Telemetry.begin` (or `TelemetryRecorder.begin`) makes the `Journey` of a generated `begin<Event>` builder and sends its start; the end builder takes the journey, so `correlation_id` and `elapsed_ms` are never typed. `Journey.scope` runs a call with the journey's id in `CorrelationScope`, which `AltuneNetworking`'s `CorrelationMiddleware` sends as `X-Correlation-ID` on every API call (a fresh id when no journey is running). `Journey.timed(.step) { ... }` times one step on the journey's clock (the steps are the client-measured `*_ms` fields of the end events, generated from the catalog as `<Start>Step`), and the end builder sends it unless the caller names the field. `JourneyEnv.continuing` starts the next journey of an event that ends one and begins another under the same id.
- `Adapters/`: `OpenAPIEventSender` (the only part that knows the generated client), `FileOutboxStore` (JSON in Application Support, entries it cannot read are skipped) and `LiveTelemetry.make`.

## How the app uses it

- Build one with `LiveTelemetry.make`, passing the bundle version as `appVersion` and a `TelemetryHost` whose store is `try FileOutboxStore.inApplicationSupport()`.
- Call `flush()` when the scene phase changes to the background (inside a background task, so the send can finish) and when it comes back.
- Call `setOwner(userID)` as soon as the signed-in user is known, and `signOut()` when they leave: sign-out clears the outbox, here and on disk, except the open entries, and starts a new session.
- Make a control an action: the app's `ActionButton` (in `apps/ios/Altune/Actions`) records `action_performed` with its catalog `ActionName`, or `JourneyActionButton` begins a journey and hands it to the closure.
- Send anything but a catalog `Screen` to `recordScreenView`: the case carries its route pattern (`/track/:provider/:externalId`), so an address with ids or the search text has no way in.

Held to `spec/cases/telemetry/*.json`, which the web tests run too; change a rule there first. The sender reports the server's own status (`SendFailure`), not `RequestFailure`, because `FailureKind` folds 403 into `unauthorized` and 504 into a timeout, and the rule needs them apart (403 is dropped, 504 is kept). The fakes and the `OutboxStoreContract` suite are in `AltuneTelemetryTesting`.

## Must not

- Send from a screen: a screen calls `Telemetry` and records; the outbox sends.
- Keep a token in the outbox or the file: the sender asks for it when it sends.
- Throw into the app when telemetry fails: a failed send is logged and queued.
- Read the bundle, the clock or the device: the version, `WallClock` and the store come in.
