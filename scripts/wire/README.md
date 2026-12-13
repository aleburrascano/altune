`scripts/wire` holds the response fields of `apps/api/openapi.json` to the usage catalog `spec/wire/usage.json`: each client that consumes a route returning a field uses it, or declares it absent with a reason.

`node scripts/wire/usage.mjs [--root <dir>] [--triage <file>]` is the whole tool, run by the `wire-usage` check (push and ci); `__tests__/usage.test.sh` is its self-test, run by the `wire-usage-tests` check (ci). Exit 0 pass, 1 a rule is broken, 2 the tree could not be read. `--triage` writes a TSV (field, consumers, web, ios, overseer, note) of the current state, `n/a` for a client that does not consume the field, and still checks; it decides nothing.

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

- **web** (strict, TypeScript checker, the `typescript` of `apps/web`). A read is a property or string element access on a value whose type has an open `string -> unknown` index signature (what `fieldsOf` returns), in a file under `adapters/http/`. The checker finds it, not the variable's name, so `fields.x`, `extras.x` and `fieldsOf(value, at).x` are all reads. A read is then followed up the syntax tree, through helper calls, `??`, `await`, local variables (every reference of the variable) and the return of a function (every reference of the function inside `adapters/http/`), until it:
  - lands in an object literal property: that is the core property it is decoded into, taken from the literal's contextual type. The field is `used` when that property is referenced by a non-test, non-generated file outside every `adapters/` folder (a view, hook, core rule or shell). A property that is only declared, only built in a literal, only read in a test, or only read inside `adapters/` is not a use;
  - lands in a condition, a `switch`, a statement on its own, or is descended into (`fieldsOf(fields.extras)` read further): decoder-only use, counted as `used`, as for a discriminant;
  - leaves the decoder as the return value of a function nobody in `adapters/http/` calls, or lands in an object with no contextual type: counted as `used`.
    A field read by no decoder is `not-decoded`; a field read but ending nowhere a client file reads is `decoded-unused`.
- **web schema ownership.** A decoder does not say which schema it parses, so reads are grouped by the value they read from (the variable's symbol, else the expression), and a group belongs to the schema whose property set is the most similar (Jaccard: shared names over names in either). Schemas that tie all own the group, so a name read for any of them counts for all of them; that can hide a gap, never invent one. A read of a name the owner schema does not have is ignored. This guess is the weakest part of the web pass: two schemas with the same property names are not told apart.
- **ios** (name based). The generated Swift client names each property in `CodingKeys` (`case trackCount = "track_count"`); that table gives the Swift name, and `snake_case` to `camelCase` is the fallback for a schema the client lacks. A field is `used` when a non-generated, non-test `.swift` file under `apps/ios/Altune` or `apps/ios/AltuneKit/Sources` has `.<name>` that is not an assignment target. It does not know the type, so `.title` read for any type counts for every schema with a `title`; this can only hide a gap.
- **overseer** (name based). `apps/api/overseer/internal/adapters/goapi/wire.generated.go` holds only the schemas the overseer decodes; each struct field carries its wire name in its `json` tag, which gives the Go name. A field is `used` when a non-generated, non-test `.go` file under `apps/api/overseer` has `.<GoName>` that is not an assignment target. It does not know the type either, so it can only hide a gap. A field the overseer's generated file lacks is `unused`.

Test files are any web path with `__tests__`, `__mocks__`, `testing` or `jest` as a folder, or a `.test.` / `.spec.` name; Swift test folders are `Tests`, `AltuneTests` and `AltuneUITests`; Go tests are `_test.go`.

## Files

- `spec.mjs` reads the routes and their response schemas, and lists the fields. `consumers.mjs` reads `spec/features` into the clients of each route and of each field.
- `web.mjs`, `ios.mjs`, `overseer.mjs` give each field a status for one client. `program.mjs` loads the TypeScript program of an app.
- `rules.mjs` reads the catalog and applies the rules. `usage.mjs` joins them and prints.

## Rules

Each failure line names the field and the client. See `spec/wire/README.md` for the catalog; the tests in `__tests__/usage.test.sh` show each rule failing on a small fixture tree.

Cost: one TypeScript program (web) is built, about 10 s of CPU on the whole tree.
