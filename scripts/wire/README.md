`scripts/wire` holds the response fields of `apps/api/openapi.json` to the usage catalog `spec/wire/usage.json`: each client that consumes a route returning a field uses it, or declares it absent with a reason.

`node scripts/wire/usage.mjs [--root <dir>] [--triage <file>]` is the whole tool, run by the `wire-usage` check (push and ci); `__tests__/usage.test.sh` is its self-test, run by the `wire-usage-tests` check (ci). Exit 0 pass, 1 a rule is broken, 2 the tree could not be read. `--triage` writes a TSV (field, consumers, web, ios, overseer, ops, note) of the current state, `n/a` for a client that does not consume the field, and still checks; it decides nothing.

## Who must use a field

The feature catalog says who calls what. A field `Schema.field` is every property of every schema reachable from a route's response (through `$ref`, `allOf`, `oneOf`, `items`). A client must use it only when it consumes a route whose response reaches that schema (`consumers.mjs`):

- `web` and `ios` consume a route of a feature when the feature has code for that platform in `code`, and neither the feature's `absent` nor the route's `absent` names it, and the route is not marked `"callers": ["expo"]` (Expo is not a client of this check: it is being replaced by `apps/web`).
- `overseer` consumes every route of a feature whose `code.server` holds `apps/api/overseer`.
- A route no client consumes (every platform absent with a reason in `spec/features`) asks nothing of its fields, and is not "the server should stop sending it": the feature's own `absent` is the reason.
- A route that no feature lists is not this check's to report: the `catalog` check fails every route without an owner.

## Statuses

- web: `used`, `decoded-unused` or `not-decoded`.
- ios and overseer: `used` or `unused`.

## What "used" means

- **web** (strict, TypeScript checker, the `typescript` of `apps/web`). A read is, in a non-test, non-generated file of `apps/web/src`:
  - a property or string element access on a value whose type has an open `string -> unknown` index signature (what `fieldsOf` returns): `fields.x`, `extras.x`, `fieldsOf(value, at).x`;
  - a call `f(record, 'x')` whose first argument has that type and whose second is a string literal (a key reader such as `textField(body, 'msg')`).
    The checker finds them, not the variable's name. A read is followed up the syntax tree, through helper calls, `??`, `await`, local variables (every reference of the variable), the return of a function (every reference of the function), an argument of `new C(...)` (the constructor parameter, then `this.x = param` or a parameter property) and an assignment to a property, until it:
  - lands in an object literal property, a class property or a parameter property: that is the core property it is decoded into (the literal's contextual type, the class). The field is `used` when that property is read, anywhere in a non-test, non-generated file, by an identifier, a destructuring or a string key, on the property itself or on a property of the same name in another interface that has exactly the same member names and that this one is assignable to (a structural twin such as a `GroupLike` the paging code takes in place of a `GroupPage`). A property that is only declared, only built in a literal, only assigned, or only read in a test is not a use;
  - lands in a condition, a `switch`, a statement on its own, or is descended into (`fieldsOf(fields.extras)` read further): decoder-only use, counted as `used`, as for a discriminant;
  - leaves a function nobody calls, a constructor of a library class, or an object with no contextual type: counted as `used`.
    A field read by no reader is `not-decoded`; a field read but ending nowhere a client file reads is `decoded-unused`.
    Reads are collected in every file under `adapters/http/`, and in other files only for a key reader call or on a payload (below), because other code reads untyped records for other reasons (telemetry, storage).
- **web readers of a family** (`spec/wire/readers.json`). Event frames are not read per screen: `core/frames.ts` parses the stream into one hand-written `ServerFrame` (`id`, `event`, `data`) and shared code reads `frame.event`, `frame.data.track_id`. The file maps such a type to the schemas it carries: `{"web": {"ServerFrame": "*Frame"}}`. Each property of the type is the field of the same name on each matching schema (`TrackAddedToPlaylistFrame.event` is `used` when `ServerFrame.event` is read by a non-test file), and an untyped read on the property that holds the payload (`frame.data.x`) is a read of `x` on the schemas the matching schemas' `data` field points to. The tool stops (exit 2) when the type is not an interface of `apps/web` or the pattern matches no schema.
- **web schema ownership, by route first.** Reads are grouped by the value they read from (the variable's symbol, a property's symbol, else the expression). The tool then traces the call chain: from a read up to the function that holds it, to every place that function is called or passed (a `listOf(..., parsePlaylist)` counts), up until a statement that contains `route('/v1/...')` (the client verb `get`, or the first argument of `send`, gives the method; with none, every method of the path). The schemas that route's response reaches are the group's candidates, and each candidate that has at least half of the names the group reads owns it. So one parser called for two routes serves both schemas, and a nested parser (a track inside a playlist) serves the nested schema. When no route is traceable, or no candidate explains half the names, the overlap rule below decides.
- **web schema ownership, by overlap (fallback).** A group belongs to the schema that has the most of the names it reads, the most similar of those (Jaccard: shared names over names in either) when several have them all. Schemas that still tie all own the group, so a name read for any of them counts for all of them. When no schema explains at least half of the names a group reads (alternative spellings such as `msg`, `message`, `error_description`), every schema that has one of the names owns it. Both can only hide a gap, never invent one. A read of a name the owner schema does not have is ignored. This guess is the weakest part of the web pass: two schemas with the same property names are not told apart.
- **ios** (name based). The generated Swift client names each property in `CodingKeys` (`case trackCount = "track_count"`); that table gives the Swift name, and `snake_case` to `camelCase` is the fallback for a schema the client lacks. A field is `used` when a non-generated, non-test `.swift` file under `apps/ios/Altune` or `apps/ios/AltuneKit/Sources` has `.<name>` that is not an assignment target. It does not know the type, so `.title` read for any type counts for every schema with a `title`; this can only hide a gap. Example: `row.hit` in `ResultRowView.swift` makes `CacheDTO.hit` count as used by ios though ios never reads that schema, so the field is declared absent for web alone.
- **overseer** (name based). `apps/api/overseer/internal/adapters/goapi/wire.generated.go` holds only the schemas the overseer decodes; each struct field carries its wire name in its `json` tag, which gives the Go name. A field is `used` when a non-generated, non-test `.go` file under `apps/api/overseer` has `.<GoName>` that is not an assignment target. It does not know the type either, so it can only hide a gap. A field the overseer's generated file lacks is `unused`.
- **ops scripts** (name based, never required). Some routes are also read by scripts: `scripts/ops/telemetry/coverage-report.sh` reads `GET /observe/telemetry/coverage`, `scripts/ops/slo/staging-proof.sh` reads `GET /observe/slos` and `scripts/ops/acq-debug.sh` reads `GET /observe/acquisition`. The catalog has no place for a script (a feature's `code` names `web`, `ios` and `server` folders, and `callers` is the legacy-client marker), and `spec/features` already derives each platform's wiring from the code, so the tool derives this one the same way: a non-test `.sh` or `.mjs` file under `scripts/ops` that names a route's path makes `ops` a supplementary consumer of the fields that route returns, and a field is `used` when one of those scripts has `.field` or `"field"` (jq and JSON keys). A script reads a few fields on purpose, so `ops` is never asked for the rest and cannot have an `absent` entry. What its use changes is the "stop sending" rule: a field every required client declares absent, but a script reads, is not one the server should stop sending.

Test files are any web path with `__tests__`, `__mocks__`, `testing` or `jest` as a folder, or a `.test.` / `.spec.` name; Swift test folders are `Tests`, `AltuneTests` and `AltuneUITests`; Go tests are `_test.go`.

## Files

- `spec.mjs` reads the routes and their response schemas, and lists the fields. `consumers.mjs` reads `spec/features` into the clients of each route and of each field.
- `web.mjs`, `ios.mjs`, `overseer.mjs`, `ops.mjs` give each field a status for one client. `readers.mjs` reads `spec/wire/readers.json`. `program.mjs` loads the TypeScript program of an app.
- `rules.mjs` reads the catalog and applies the rules. `usage.mjs` joins them and prints.

## Rules

Each failure line names the field and the client. See `spec/wire/README.md` for the catalog; the tests in `__tests__/usage.test.sh` show each rule failing on a small fixture tree.

Cost: one TypeScript program (web) is built, about 10 s of CPU on the whole tree.
