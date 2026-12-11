`scripts/spec` owns the one reader of each catalog under `spec/` and the generator that writes code from them.

## Files

- `events.mjs` reads `spec/events/catalog.json` into typed entries and fails with the file, the entry and the field. It is the only parser of that file.
- `errors.mjs` does the same for `spec/errors/codes.json`.
- `fieldsGo.mjs` and `undeclaredSql.mjs` write what the catalog's fields become: the Go table that `apps/api/shared/eventfields` checks a payload against, and the ops query that counts the keys no event declares.
- `journeys.mjs` reads the `altune.app/start` and `altune.app/end` annotations of `spec/slo` (through `sloSpec.mjs`) into the journeys the generators emit: which start events each end event accepts, which events start a journey, and the area (the SLO file) that splits the Swift builders into files under the SwiftLint file and type length limits.
- `webEvents.mjs` and `iosEvents.mjs` write the typed builders. Each field is typed from the catalog (boolean, number, an enum union, a distinct id type, a typed row list); an optional field takes `null` for a value sent as null and nothing for a value left out (`T | null | undefined` on web, `T??` on iOS). `begin<Name>(env, ...)` starts a journey and returns it with its start event, `end<Name>(journey, ...)` takes only a journey of one of the starts the SLO files give, and the journey supplies `correlation_id` and `elapsed_ms` from `JourneyEnv.nowMs`, which the shell injects from a monotonic clock. A journey ends once, and a second end returns nothing. The `session` marker becomes `sessionOf` (web) and `EventType.session(payload:)` (iOS), and the catalog's `action_performed` takes its `action` from the `actions` of `spec/features/*.json`.
- `genspec.mjs` writes the generated files. `--check` writes nothing and fails when a file differs from a fresh generation; `scripts/check/checks/spec-generated.sh` runs it, with its self-test in `__tests__/genspec.test.sh`. `--uses <event>` lists the SLOs that name an event as their start or end, read through `sloSpec.mjs`.

- `genslo.mjs` writes `slo_definitions.generated.go` into the monitoring module's domain package and `slo_synth.generated.json` (each SLO's good and bad journey, read by the monitoring integration test) from `spec/slo/*.yaml` and the event catalog. Each event is read from the table of its channel, `client_events` for operational and `search_events` for discovery, a timed pair may span both, and every query skips rows flagged `synced_from_prod`. `sloSpec.mjs` reads the YAML and `_global.yaml`, `sloPredicates.mjs` holds the predicate grammar, `sloModel.mjs` resolves each SLO against the catalog and builds the SQL, `sloGo.mjs` writes the Go and `sloSynth.mjs` derives a good and a bad journey per SLO. `--check` fails when either file differs from a fresh generation, and `--synth` prints those journeys as JSON. Its self-test, `__tests__/genslo.test.sh`, runs against the fixture catalog and SLOs in `__tests__/fixtures/slo`, and `spec-generated.sh` runs it and then runs `--check` on the fixture tree, whose generated file is committed, so a change to the output shows as a diff in the fixture. `spec-generated.sh` also runs `--check` on the repo's own `spec/slo`.

## Predicate grammar

A key under `metricSource.spec` names a field of the end event (or of the start event when the end event lacks it) in camelCase; the field is the snake_case form.

- `endWithinMs: N` is `elapsed_ms <= N`; `<stem>WithinMs: N` is `<stem>_ms <= N`.
- `max<Stem>: N`, `<stem>AtMost: N` and `<stem>Max: N` are `<=`; `<stem>Min: N` is `>=`.
- `not<Stem>: V` is `<>`; a boolean or enum literal is `=`; a string `'a-b'` on an integer field is `BETWEEN a AND b`.
- A numeric field with no operator in its key fails, and the message names the rename.
- `journey` is prose for people and selects nothing.
- Every value is checked against the field's type, `minimum`, `maximum` or enum `values`, and only boolean, integer, number and enum fields can be compared, so no id or text reaches a query.
- `altune.app/start` and `altune.app/end` name catalog events exactly; an SLO with both is a timed pair, with only `end` an instance, and on `api-routes` a route.
- In a timed pair, `endWithinMs` reads the end event's `elapsed_ms` only. A `total` predicate on an end field never drops a start that got no end: such a start still counts once it is older than the largest limit plus 30 s.
- A start with no `correlation_id` is not counted at all, so a client that stops sending the id makes its SLO quiet; PR 4's integration test and the scoreboard must show the start count beside it.
- A route SLO's total takes only `route`; its good takes the same `route` and may add `notStatus` (an integer from 100 to 599) and `notRejectReason` (lower snake case), the two keys the route outcomes series defines.

## Must not

- Parse a catalog anywhere else: a second parser is a second rule set, and the two drift.
- Type `elapsed_ms` or `correlation_id` by hand on a journey end: the end builder takes the `Journey` and supplies both from the injected monotonic clock.
- Send an event that has no generated builder: web and iOS generate a typed builder for every `live` and `planned` event, and a journey end has `end<Name>` (plus `build<Name>` while none of its start events is live).
- Edit a `*.generated.*` file by hand: the next generation overwrites it, and `--check` fails.
- Write a comment or a user-facing text into a generated file.
- Add a package: the scripts use only `node:` modules and `gofmt`, and `genslo.mjs` also imports `js-yaml`, which `scripts/check/slo-specs.mjs` already uses.
- Parse `spec/slo` anywhere else: `sloSpec.mjs` is its only reader for generation, and the catalog is read only through `events.mjs`.
