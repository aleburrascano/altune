`catalog.json` lists every event a client may send, who sends it and what its fields may hold. It is read only by `scripts/spec/events.mjs`; Go, TypeScript and Swift code is generated from it by `scripts/spec/genspec.mjs`.

## An event

| Key | Holds |
| --- | --- |
| `name` | The wire name, lower snake case. |
| `channel` | `discovery` (sent to `/v1/discovery/events`) or `operational` (sent to `/v1/telemetry/events`). |
| `status` | `live`, `planned` or `legacy`, below. |
| `session` | Optional. `required` (default): sent with the person's token. `none`: sent to the signed-out endpoint with no user. `either`: sent to whichever endpoint fits the state the app is in, as for the cold-launch events. Or `{"none_when": {"field": "area", "values": ["signin"]}}` for an event that goes signed out when an enum field holds one of the listed values. Generated into `sessionOf` on web and `EventType.session(payload:)` on iOS. |
| `senders` | The platforms that send it, each with its transport: `{"web": "outbox", "ios": "api"}`. `outbox` queues the event and retries it, built only by its generated `build<Name>`. `api` sends it at once through the generated API client, and the request is typed with its schema (`DiscoveryEventRequest` or `ClientEventRequest`). `expo` may be listed (`{"expo": "outbox"}`) on a `legacy` event, which it must be the only sender of, and on a `planned` event Expo sends today; every `expo` entry is deleted with `apps/expo`. `server` (transport `pipeline`) marks an `operational` `live` event the Go server records itself from the acquisition pipeline, at the moment it knows the fact; it is then the only sender, no client relays it, and it is stored with `platform = 'server'`. A client may not post it: the endpoint refuses it as an unknown event, and web and iOS get no builder for it. The server accepts an event, and it is in the OpenAPI enum, exactly when it lists at least one sender; an event with no sender is refused. |
| `senderReason` | Why only one platform sends a `live` event. Required then, and only then. |
| `aliases` | Old wire names the server still accepts. Only the two legacy events have any, and they are deleted with `apps/expo`. |
| `meaning` | One line on when the event is sent. |
| `fields` | What the payload may hold, below. |
| `example` | A payload the server must accept. |

A user action is not listed here. It is an `actions` entry of `spec/features/<id>.json` (`id`, `screen`, `event`), and `scripts/check/actions.mjs` holds those entries to this catalog. An action with no event of its own sends `action_performed`, whose `action` field takes its values from those ids and carries no text.

Which SLO names an event is not stored here. It is read from `spec/slo`: `node scripts/spec/genspec.mjs --uses <event>` lists the SLOs that name an event as their start or end.

## Screens

`screens` lists every screen of the web and iOS apps, and `screen_view` carries the one that came into view as its `screen` field, an `enum` that takes its values from this list (`"from": "screens"`) instead of listing them again.

| Key | Holds |
| --- | --- |
| `name` | The screen name, lower snake case. The wire value, and the case name in the generated Swift `Screen` enum. |
| `route` | The route pattern, such as `/library/albums/:identityKey`, never an address with ids or a query. `*` is the screen for a path that matches none. |
| `access` | `signed_in` (shown to a person with a session) or `signed_out`. |
| `platforms` | `web`, `ios` or both. |
| `senderReason` | Why only one platform has the screen. Required then, and only then. |

Every screen sends `screen_view`, and the `screen` field takes all of them. The event's `session` marker (`{"none_when": {"field": "screen", "access": "signed_out"}}`) makes a `signed_out` screen's view go to the public endpoint `POST /v1/public/telemetry/events` with no token and no session id, and a `signed_in` screen's view to the telemetry endpoint. Every catalog screen is held to the same check, so a catalog screen the app never names, or a name the catalog lacks, fails. A screen an app shows is `signed_out` or `signed_in` by the state it is shown in, so a view shown in both states has one catalog screen for each (`link_failure` and `link_failure_in_session`).
The web names its screens in `Routes.tsx` and the iOS app in `apps/ios/Altune`. A web test (`apps/web/src/web/__tests__/Routes.test.ts`) holds the web routes to the web screens here, and `scripts/check/screens.mjs` holds every iOS screen to a `.screenView(.name)` call or a `var <name>: Screen` property. So a screen added in one place and not here, or here and not in the app, fails.

## Event id

Every event carries an `event_id`, a non-nil UUID that the client gives every outbox entry. The server refuses an event without one and stores a repeated id once, so a retried send is safe. There is no per-event exception.

## Status

- `live`: sent by every platform in `senders`, and by no other. A server event is checked differently: some non-test Go file under `apps/api/download/internal` must name it in quotes, and it needs no shared case.
- `planned`: an SLO names it and no web or iOS code sends it yet, and every `planned` event is named by an SLO or used as the `event` of an action in `spec/features` (`action_performed`, the fallback event of `scripts/check/actions.mjs`, counts as used) (`scripts/check/slo-specs.mjs`). Its senders are empty, so the server refuses it, unless Expo already sends it (`failure_shown`). The mark is removed, and web and iOS senders are added, the day the event ships, and a `discovery` event gets its search interaction type, in `apps/api/search/internal/domain/events.go`, that day.
- `legacy`: accepted by the server and sent only by `apps/expo`, so its senders are exactly `expo`. No web or iOS code sends it and no SLO names it. Every legacy event is deleted in the same pull request that deletes `apps/expo`. Expo is never required to send anything.

`scripts/check/event-catalog.mjs` holds these rules, outside tests and generated files: a live event is sent by every platform it lists, in the transport it lists, and by no other (an `outbox` event by a call of its generated `build<Name>`; an `api` event by a file that also types its request with the generated schema, and on iOS names it as `_type: .name`); no code inside the iOS `AltuneTelemetry` module builds a `ClientEvent` by hand. Outside that module the compilers hold it: `ClientEvent`'s initializer is internal, and the web outbox takes only the `BuiltEvent` that a generated builder returns, so a hand-written event fails to compile; a planned or legacy event is sent by no web or iOS code; every live event is named in the `expect` of a case in `spec/cases/telemetry`. The check has no exception for `apps/expo`: it reads `apps/expo/src` only to confirm that a planned event listing `expo` is named there, and skips that once the folder is deleted.

## Fields

A field describes how something happened, never what the person listened to or typed. There is no free-text type: a field is one of

- `boolean`;
- `integer` or `number`, with `minimum` and `maximum`;
- `enum`, with its `values`, for example a `source` of search, library or queue;
- `id`, naming a kind in `idKinds` (`track_id`, `provider`, `route`), which sets its `maxLength`. An id holds letters, digits and `_ . : ~ / ( ) [ ] * -`, so a route pattern is one, and an empty id means none;
- `server_key`, a key the server issued in its own results and the client echoes back verbatim, never builds (`result_signature`). It is any text of at most `maxLength` characters with no control character, since the server decides its shape (today `kind|normalized title|normalized subtitle`). Making it an opaque hash is a later server change, and then it becomes an `id`;
- `diagnostic`, text that code produced with a `maxLength`, allowed only on `client_error`;
- `rows`, a list of at most `maxRows` rows, each holding the `fields` it declares, which are scalars: a row has no rows or diagnostic inside.

A field that is not `required` may be null. `session_id` and `correlation_id` are on every event, so none declares them. The one exception is an event that carries the correlation id of a request the server answered (`client_error`): it declares `correlation_id` as an `id` of the `correlation_id` kind, whose `maxLength` is the server's 64, and the client lifts it to the event's own `correlation_id` before sending. A value outside the server's letters, digits, `-` and `_` is left out by the client, since the server refuses the whole event for it.

A title, an artist, an album, a subtitle or a query is never a field. Name the item by its id: `provider` and `external_id`, `track_id` or `result_signature`.

## Server strictness

Both servers hold a payload to the declarations in this file, through `apps/api/shared/eventfields` (`specs.generated.go`, written from the catalog). A declared field of the wrong type, outside its bounds, with an enum value that is not listed, or an id that is too long or holds a character outside the set above, is a 400 that names the field. A null is accepted, and so is a field the catalog does not declare: it is stored unchanged.

`undeclared-event-fields.sh` (`apps/api/deploy/ops`, written from the catalog too) counts the undeclared keys that stored events carry. Rejecting them comes with the deletion of `apps/expo`, which still sends the old fields to production, and only after 14 days in which that report is empty.

An old build keeps working: it still sends the undeclared keys, which are stored, and a declared field it sends with a valid value passes. The one change for it is a declared field with a value outside the bounds above, which is now a 400 where it used to be stored.

## Checks

`scripts/check/event-catalog.mjs` also holds every payload that a `spec/cases/telemetry` case expects for a live event to the declarations: no undeclared field, and each value of its type and bounds. So a field that is dropped or retyped here fails until the shared cases, and with them the web and iOS builders, follow.
