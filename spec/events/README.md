`catalog.json` lists every event a client may send, who sends it and what its fields may hold. It is read only by `scripts/spec/events.mjs`; Go, TypeScript and Swift code is generated from it by `scripts/spec/genspec.mjs`.

## An event

| Key | Holds |
| --- | --- |
| `name` | The wire name, lower snake case. |
| `channel` | `discovery` (sent to `/v1/discovery/events`) or `operational` (sent to `/v1/telemetry/events`). |
| `status` | `live`, `planned` or `legacy`, below. |
| `senders` | The platforms that send it, each with its transport: `{"web": "outbox", "ios": "api"}`. `outbox` queues the event and retries it, built only by its generated `build<Name>`. `api` sends it at once through the generated API client, and the request is typed with its schema (`DiscoveryEventRequest` or `ClientEventRequest`). |
| `senderReason` | Why only one platform sends a `live` event. Required then, and only then. |
| `aliases` | Old wire names the server still accepts. Only the two legacy events have any, and they are deleted with `apps/expo`. |
| `meaning` | One line on when the event is sent. |
| `fields` | What the payload may hold, below. |
| `example` | A payload the server must accept. |

Which SLO names an event is not stored here. It is read from `spec/slo`.

## Event id

Every event carries an `event_id`, a non-nil UUID that the client gives every outbox entry. The server refuses an event without one and stores a repeated id once, so a retried send is safe. There is no per-event exception.

## Status

- `live`: sent by every platform in `senders`, and by no other.
- `planned`: an SLO names it and no platform sends it yet. The mark is removed the day the event ships.
- `legacy`: accepted by the server and sent only by `apps/expo`. No web or iOS code sends it and no SLO names it. Every legacy event is deleted in the same pull request that deletes `apps/expo`. Expo is never required to send anything.

`scripts/check/event-catalog.mjs` holds these rules, outside tests and generated files: a live event is sent by every platform it lists, in the transport it lists, and by no other (an `outbox` event by a call of its generated `build<Name>`; an `api` event by a file that also types its request with the generated schema, and on iOS names it as `_type: .name`); no code inside the iOS `AltuneTelemetry` module builds a `ClientEvent` by hand. Outside that module the compilers hold it: `ClientEvent`'s initializer is internal, and the web outbox takes only the `BuiltEvent` that a generated builder returns, so a hand-written event fails to compile; a planned or legacy event is sent by nobody; every live event is named in the `expect` of a case in `spec/cases/telemetry`. The check has no exception for `apps/expo`, which it never reads.

## Fields

A field describes how something happened, never what the person listened to or typed. There is no free-text type: a field is one of

- `boolean`;
- `integer` or `number`, with `minimum` and `maximum`;
- `enum`, with its `values`, for example a `source` of search, library or queue;
- `id`, naming a kind in `idKinds` (`track_id`, `release_id`, `search_id`), which the server already holds and can join on;
- `diagnostic`, text that code produced with a `maxLength`, allowed only on `client_error`.

A title, an artist, an album or a query is never a field. Name the item by its id.

## Server strictness

The server stores a field the catalog does not declare. Rejecting undeclared fields comes with the deletion of `apps/expo`, which still sends the old fields to production, and only after 14 days in which production `client_events` holds no undeclared key.
