`scripts/catalog` checks the feature files in `spec/features` against the other catalogs and the code.

- `cli.mjs` is the entry point: `--validate <dir>`, `--report`, `--only <id>`, `--todo <id>`, `--draft <dir>`, or no mode for the full check. Exit 0 pass, 1 a rule is broken, 2 nothing could be checked.
- `model.mjs` holds the feature file shape and its validator. `resolve.mjs` decides who owns each item and runs each kind's wiring check. `report.mjs` prints the problems and the red list. `draft.mjs` writes the first feature files from `draft.seed.json`.
- `context.mjs` loads `spec/catalog.config.json` and the kind adapters it names. `files.mjs` and `kind.mjs` are the small helpers the adapters share.
- `kinds/` holds one adapter per catalog (`kinds/README.md`).

`spec/features/README.md` says what a feature file holds and how an item gets its owner. Paths and platform names live in `spec/catalog.config.json`, never in `model.mjs`, `resolve.mjs`, `cli.mjs` or `report.mjs`.

The self-test is `__tests__/catalog.test.sh`, run by the `features` check. Its fixtures are in `__tests__/fixtures/repo`.
