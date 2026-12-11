`scripts/spec` owns the one reader of each catalog under `spec/` and the generator that writes code from them.

## Files

- `events.mjs` reads `spec/events/catalog.json` into typed entries and fails with the file, the entry and the field. It is the only parser of that file.
- `errors.mjs` does the same for `spec/errors/codes.json`.
- `fieldsGo.mjs` and `undeclaredSql.mjs` write what the catalog's fields become: the Go table that `apps/api/shared/eventfields` checks a payload against, and the ops query that counts the keys no event declares.
- `genspec.mjs` writes the generated files. `--check` writes nothing and fails when a file differs from a fresh generation; `scripts/check/checks/spec-generated.sh` runs it, with its self-test in `__tests__/genspec.test.sh`.

## Must not

- Parse a catalog anywhere else: a second parser is a second rule set, and the two drift.
- Build an iOS event whose transport is `api` with a generated builder: iOS sends it through the generated OpenAPI client, so the catalog's transport keeps a builder nothing calls from being generated.
- Edit a `*.generated.*` file by hand: the next generation overwrites it, and `--check` fails.
- Write a comment or a user-facing text into a generated file.
- Add a package: the scripts use only `node:` modules and `gofmt`.
