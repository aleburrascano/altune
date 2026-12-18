go-api developer tools: the lint guardrails, migration safety, API contract, mutation and test-sharding scripts, and wire-contract regeneration.

The checks in `apps/api/checks/` call these scripts, and each has its test in `__tests__/`. Run any of them from the repo root, for example `bash apps/api/scripts/contract.sh`.

- `breaking-changes.sh`, `contract.sh`: the OpenAPI spec keeps its promises and declares 503 and query bounds.
- `capability-probes.sh`, `noop-reachable.sh`, `deadcode.sh`, `ruleguard-selftest.sh`: Go source guardrails.
- `migration-banned.sh`, `migration-prefixes.sh`, `migrations-append-only.sh`, `test-backend-migrate.sh`: migration rules and applying them to a test database.
- `mutate.sh`: mutation-tests the Go lines a change touched.
- `affected-packages.sh` with `test-reads`: the Go packages a change can affect, through the imports and the files the tests open.
- `test-shard.sh` with `test-timings`: deals the affected Go packages over CI shards by their seconds, every package on main, and runs the affected ones on push. `log-test-reads.sh` logs what its tests open, which `affected-packages.sh --verify` then holds against `test-reads`.
