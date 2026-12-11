`telemetry` owns which events and errors the web app reports, and how they survive a slow or lost connection.

The web port of `apps/expo/src/shared/telemetry`. Discovery events (`results_shown` and the rest of the search types) go to `POST /v1/discovery/events`; every other type (`screen_view`, `client_error`, ...) goes to `POST /v1/telemetry/events` (`core/events.ts`, `eventPath`). The event types, their channels and one `build<Name>` per event the web sends come from `spec/events/catalog.json` through `src/generated/events.generated.ts` (`node scripts/spec/genspec.mjs`); an event is built only with its builder, which returns a `BuiltEvent` (the only type the outbox and `record` accept, so a hand-written `{ type: 'play' }` fails `tsc`), and carries an `event_id` the server requires. Payload keys are Expo's: `session_id` in every payload, `correlation_id` lifted to the top level of an operational event, `suppressed_repeats` on a repeated client error. The server owns what it does with them; the client never decides what an event means.

Every event goes through one bounded outbox (`shell/outbox.ts`), which the page keeps in `localStorage` through `createOutboxStorage`, so a reload or a closed tab loses nothing. It holds at most 50 events (at most 20 of them `client_error` or `download_ui`, which give way to the others), sends them in batches of 5 sent together (the server takes one event per request), waits a second after the first event so a burst leaves together, and flushes at once when the page is hidden or comes back online. The send uses `keepalive`, so a request started as the page hides can finish. A refused event (a 4xx other than 401, 408 and 429) is dropped; no connection stops the pass; anything else stays queued and the next pass waits 1 to 2 seconds, doubling to at most 5 minutes (`core/retry.ts`). An event belongs to the signed-in user who made it (`setOwner`), and sign-out clears the outbox and starts a new session.

`shell/clientErrors.ts` reports `uncaught`, `unhandled_rejection`, `boundary`, `query`, `mutation` and `playback` errors with the message cut to 500 characters and the stack to 4000. The same error (source, message and the first 200 stack characters) inside a minute is sent once and counted. A cancelled query, or one that ended with the session, is not an error.

`core/impressions.ts` holds the search impression rules: a result counts as seen when half of it is in view, one `results_shown` per search id, carrying a row (`result_signature`, `position`, `provider`, `confidence`) for every result. `useTelemetry()` reads the instance from `TelemetryProvider`, and records nothing when there is none.

`core/discoveryEvents.ts` builds the rest of the discovery events with the payload keys of `spec/events/catalog.json`, which names an item by its ids (`provider` and `external_id`, `track_id`, `result_signature`) and never by its title, artist, album or subtitle: `result_clicked`, `library_add`, `search_failed`, `search_degraded`, the `wrong_album` payload and the `play`, `skip` and `completed` listen events (`surface` is always `null`: the web player has no queue source). A `client_error` carries the `X-Correlation-ID` the server stamped on a refused reply (`ApiError.correlationId`), and the app version is the build's commit sha (`__BUILD_SHA__`, set by Vite from `ALTUNE_BUILD_SHA`, `GITHUB_SHA` or the checked-out commit, else `dev`).

Held to `spec/cases/telemetry/*.json` (`__tests__/sharedCases.ts` loads them), which the Swift app runs too; change a rule there first.

## Must not

- Send from a screen: a view calls `useTelemetry()` and records; the outbox sends.
- Put an address with ids or the search text in a `screen_view`: send the catalog screen name, which carries its route pattern (`recordScreenView(screen)`, `ScreenName` from the catalog's `screens`).
- Block or throw into the page when telemetry fails: a failed send is logged and queued.
- Hold state at module level: it belongs to one `createTelemetry` instance.
- Keep a token in the outbox: the sender asks for it when it sends.
