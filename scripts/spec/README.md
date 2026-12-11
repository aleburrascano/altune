`scripts/spec` owns the one reader of each catalog under `spec/` and the generator that writes code from them.

## Files

- `events.mjs` reads `spec/events/catalog.json` into typed entries and fails with the file, the entry and the field. It is the only parser of that file.
- `errors.mjs` does the same for `spec/errors/codes.json`.
- `fieldsGo.mjs` and `undeclaredSql.mjs` write what the catalog's fields become: the Go table that `apps/api/shared/eventfields` checks a payload against, and the ops query that counts the keys no event declares.
- `sloUses.mjs` reads the `altune.app/start` and `altune.app/end` annotations of `spec/slo`, for `genspec.mjs --uses <event>`, which lists the SLOs that name an event.
- `genspec.mjs` writes the generated files. `--check` writes nothing and fails when a file differs from a fresh generation; `scripts/check/checks/spec-generated.sh` runs it, with its self-test in `__tests__/genspec.test.sh`.

- `genslo.mjs` writes `slo_definitions.generated.go` into the monitoring module's domain package from `spec/slo/*.yaml` and the event catalog. `sloSpec.mjs` reads the YAML and `_global.yaml`, `sloPredicates.mjs` holds the predicate grammar, `sloModel.mjs` resolves each SLO against the catalog and builds the SQL, `sloGo.mjs` writes the Go and `sloSynth.mjs` derives a good and a bad journey per SLO. `--check` fails when the file differs from a fresh generation, and `--synth` prints those journeys as JSON. Its self-test, `__tests__/genslo.test.sh`, runs against the fixture catalog and SLOs in `__tests__/fixtures/slo`, and `spec-generated.sh` runs it and then runs `--check` on the fixture tree, whose generated file is committed, so a change to the output shows as a diff in the fixture. It does not check the repo's own `spec/slo` yet: the SLO files must name catalog events first.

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
- A route SLO takes only `route`, the same on good and total, until the route outcomes series defines more.

## Must not

- Parse a catalog anywhere else: a second parser is a second rule set, and the two drift.
- Build an iOS event whose transport is `api` with a generated builder: iOS sends it through the generated OpenAPI client, so the catalog's transport keeps a builder nothing calls from being generated.
- Edit a `*.generated.*` file by hand: the next generation overwrites it, and `--check` fails.
- Write a comment or a user-facing text into a generated file.
- Add a package: the scripts use only `node:` modules and `gofmt`, and `genslo.mjs` also imports `js-yaml`, which `scripts/check/slo-specs.mjs` already uses.
- Parse `spec/slo` anywhere else: `sloSpec.mjs` is its only reader for generation, and the catalog is read only through `events.mjs`.
