`scripts/spec` owns the one reader of each catalog under `spec/` and the generator that writes code from them.

## Files

- `events.mjs` reads `spec/events/catalog.json` into typed entries and fails with the file, the entry and the field. It is the only parser of that file.
- `genspec.mjs` writes the generated files. `--check` writes nothing and fails when a file differs from a fresh generation; `scripts/check/checks/spec-generated.sh` runs it.

## Must not

- Parse a catalog anywhere else: a second parser is a second rule set, and the two drift.
- Edit a `*.generated.*` file by hand: the next generation overwrites it, and `--check` fails.
