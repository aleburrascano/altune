Plain JSON cases for the telemetry rules: what is sent and where, how the outbox keeps, batches and retries events, which errors are reported, and when a search impression counts. They are the one source of the rules: the web tests (`apps/web/src/shared/telemetry/__tests__/`, loading through `sharedCases.ts`) and the Swift tests load them from here by path. Nothing copies them. A rule changes here first, and each platform's test then fails until its code agrees. Write the expected values by hand from the rule, never from the output of the code under test.

Event bodies use the wire keys of `apps/api/openapi.json` (`DiscoveryEventRequest`, `ClientEventRequest`), which the Expo app sends too. The server owns what it does with them. Every file is a set of named sections, each a list of `{ name, ... }` rows. A text field may be `{ "repeat": "x", "count": 600, "suffix": "…" }`, which stands for `x` repeated `count` times followed by the optional `suffix`.

## `outbox.json`

- `limits`: `maxEntries`, `maxDiagnosticEntries`, `batchSize`, `flushDelayMs` (how long a first event waits so a burst goes out together).
- `cap`: `{ max, maxDiagnostic, entries: [{ id, type }], expectKept }`. Label events (every type but `client_error` and `download_ui`) keep the newest `max`; diagnostic events keep the newest `min(maxDiagnostic, max - labelsKept)`. `expectKept` is the ids, in the original order.
- `dedupe`: entries with one id collapse to the latest, standing where the first stood.
- `batch`: `{ size, queue, attempted, expect }`. The next batch is the first `size` queued ids not yet tried in this pass.
- `owner`: `{ owner, entries: [{ id, owner, open? }], expectSendable, expectKeptAfterSwitch, expectKeptAfterSignOut }`. Only entries of the current owner (`null` meaning none) are sent; learning a non-null owner drops the others, learning `null` drops nothing. An `open` entry has no owner: it is sent whoever is signed in, with no token, to the public path, and is kept when the owner changes and when the person signs out (signing out keeps only the open entries).
- `open`: `{ type, screen?, area?, signedIn, expectOpen }`. Whether an event goes to the public path. An event whose catalog `session` is `none` is open, `screen_view` of a signed-out screen and `failure_shown` of a sign-in area are open by their payload, an event whose `session` is `either` is open while nobody is signed in, and the rest need the session.
- `persistWindowMs` and `persist`: `{ lastWriteMs, nowMs, expectAllowed }`. The outbox is written at most once in the window, from a monotonic clock: a write inside the window is held back and made at the end of a send pass, on a flush and when the app goes to the background; the first write, and one after a clock that went backwards, is made at once.

## `retry.json`

- `backoff`: `{ failedPasses, random, expectMs }`: equal jitter over a 2 s base doubling per failed pass, capped at 300 s, `random` in `[0, 1]`.
- `outcome`: `{ error: { kind: "api" | "network" | "other", status? }, expect }`. `dropped` (a 4xx the server will not accept, except 401, 408 and 429), `offline` (no connection, so the pass stops) or `retry`.
- `gate`: a flush that asks while a retry is scheduled in the future does nothing.

## `client-errors.json`

- `reported`: `{ source, kind, expect }`. A cancelled call or one that ended with the session is not reported when it came from a query or a mutation; every other error is.
- `payload`: `{ source, appVersion, error: { message, stack?, correlationId? }, expect }`: the payload of a `client_error` event (message cut at 500, stack at 4000, with a marker).
- `dedupe`: `{ steps: [{ atMs, source, message, stack? }], untilMs, expect }`. Errors with the same source, message and first 200 stack characters inside 60 s are reported once; the repeats are counted and reported with `suppressed_repeats` when the window ends. `expect` lists what was queued and the time it was queued.

`client-errors.json` also has `facts`: `{ error: { kind: "api" | "plain", status?, message, correlationId? }, expectCorrelationId }`. A refused API call carries the correlation id the server stamped on its reply (null when it had none); any other error carries none.

## `discovery-events.json`

The events a client builds from what the person did, with Expo's payload keys. A key with no value is left out, never sent as null, except the ones a row shows as null.

- `resultClicked`: `{ searchId, tapped, rowPosition, ranked, expect }`. `position` is the tapped result's index in `ranked` (the whole result list), else `rowPosition`.
- `rank`: `{ tapped, ranked, expect }`. The same kind and source (a non-empty external id) wins, else the same non-empty `resultSignature`, else -1.
- `libraryAdd`, `wrongAlbum`, `searchFailed` (`null` for a cancelled call), `searchDegraded` (only providers whose status is not `ok`) and `listen` (`play`, `skip`, `completed`; `dwell_ms` is rounded).

## `listen-signals.json`

`threshold` (`durationMs`, `expectMs`: a listen counts at 30 seconds or half of a shorter track) and `sequences`: `{ steps, expect }` where each step is the player's `{ track, phase, positionMs, durationMs }` (`track` null when the queue is empty) and `expect` lists `{ at, type, track, dwellMs }`. `play` fires once per track when the position first reaches the threshold, ignoring the position the track was opened at. Leaving a track (another one starts) after listening is `skip`, or `completed` within 2 seconds of its end. A track that ends is `completed` once. An emptied queue sends nothing.

## `events.json`

- `paths`: the route of each channel, and `open`, the public route that takes an open event (see `open` in `outbox.json`) with no token and no `session_id` in its payload. Which channel a type is on is in `spec/events/catalog.json`, which both suites read.
- `openHeaders`: the headers every request to the open path carries, because the server takes the platform (`web` or `ios`) and the build from them and refuses an event without them.
- `pathOf`: `{ type, open, expect }`. The path a sender posts an event to.
- `wire`: how an event becomes the request body: session id into the payload, the id and time, the correlation id lifted to the top level of an operational event, and no owner.
- `screenView`: the event for a route (the pattern, never the address with its ids). A signed-out screen builds the same event; it is sent to the public path (see `open` in `outbox.json`).
- `session`: when a quiet gap (over 30 minutes) starts a new session.

## `impressions.json`

`visibleFrom` and `visible` (a result counts as seen at half in view), `rows` (the rows of a `results_shown` payload), `emit` (one impression per search, only once something is in view and only for a search with an id and results) and `event` (the whole event).
