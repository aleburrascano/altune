`scripts/wire` holds every response field of `apps/api/openapi.json` to the usage catalog `spec/wire/usage.json`: each client uses the field or declares it absent with a reason.

`node scripts/wire/usage.mjs [--root <dir>] [--triage <file>]` is the whole tool, run by the `wire-usage` check (push and ci); `__tests__/usage.test.sh` is its self-test, run by the `wire-usage-tests` check (ci). Exit 0 pass, 1 a rule is broken, 2 the tree could not be read. `--triage` writes a TSV (field, web, expo, ios, note) of the current state and still checks; it decides nothing.

## Files

- `spec.mjs` lists the response fields: every property of every schema reachable from `paths.*.*.responses` (through `$ref`, `allOf`, `oneOf`, `items`), keyed `Schema.field`.
- `web.mjs`, `expo.mjs`, `ios.mjs` give each field a status for one client. `program.mjs` loads the TypeScript program of an app with the `typescript` installed in that app.
- `rules.mjs` reads the catalog and applies the rules. `usage.mjs` joins them and prints.

## Statuses

- web: `used`, `decoded-unused` or `not-decoded`.
- expo and ios: `used` or `unused`.

## What "used" means

- **web** (strict, TypeScript checker). A read is a property or string element access on a value whose type has an open `string -> unknown` index signature (what `fieldsOf` returns), in a file under `adapters/http/`. The checker finds it, not the variable's name, so `fields.x`, `extras.x` and `fieldsOf(value, at).x` are all reads. A read is then followed up the syntax tree, through helper calls, `??`, `await`, local variables (every reference of the variable) and the return of a function (every reference of the function inside `adapters/http/`), until it:
  - lands in an object literal property: that is the core property it is decoded into, taken from the literal's contextual type. The field is `used` when that property is referenced by a non-test, non-generated file outside every `adapters/` folder (a view, hook, core rule or shell). A property that is only declared, only built in a literal, only read in a test, or only read inside `adapters/` is not a use;
  - lands in a condition, a `switch`, a statement on its own or is descended into (`fieldsOf(fields.extras)` read further): decoder-only use, counted as `used`, as the issue says of a discriminant;
  - leaves the decoder as the return value of a function nobody in `adapters/http/` calls, or lands in an object with no contextual type: counted as `used`.
    A field read by no decoder is `not-decoded`; a field read but ending nowhere a client file reads is `decoded-unused`.
- **web schema ownership.** A decoder does not say which schema it parses, so reads are grouped by the value they read from (the variable's symbol, else the expression), and a group belongs to the schema whose property set is the most similar (Jaccard: shared names over names in either). Schemas that tie all own the group, so a name read for any of them counts for all of them, which can only hide a gap, never invent one. A read of a name the owner schema does not have is ignored. The ownership guess is the weakest part of the web pass: two schemas with the same property names are not told apart.
- **expo** (TypeScript checker). A field is `used` when an identifier or string key in a non-generated, non-test source under `src/` resolves to the property declaration in `wire.generated.ts` (`components.schemas.<Schema>.<field>`). A literal that builds a value does not resolve to it, so writing is not a use.
- **ios** (name based). The generated Swift client names each property in `CodingKeys` (`case trackCount = "track_count"`); that table gives the Swift name, and `snake_case` to `camelCase` is the fallback for a schema the client lacks. A field is `used` when a non-generated, non-test `.swift` file under `apps/ios/Altune` or `apps/ios/AltuneKit/Sources` has `.<name>` that is not an assignment target. It does not know the type, so `.title` read for any type counts for every schema with a `title`; this can only hide a gap.

Test files are any path with `__tests__`, `__mocks__`, `testing` or `jest` as a folder, or a `.test.` / `.spec.` name; Swift test folders are `Tests`, `AltuneTests` and `AltuneUITests`.

## Rules

Each failure line names the field and the client. See `spec/wire/README.md` for the catalog and the rules; the tests in `__tests__/usage.test.sh` show each rule failing on a small fixture tree.

Cost: two TypeScript programs (web and expo) are built, about 25 s of CPU on the whole tree.
