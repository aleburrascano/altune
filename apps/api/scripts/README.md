go-api developer tools: the lint guardrails, migration safety, API contract, mutation and test-sharding scripts, and wire-contract regeneration.

The checks in `apps/api/checks/` call these scripts, and each has its test in `__tests__/`. Run any of them from the repo root, for example `bash apps/api/scripts/contract.sh`.

- `breaking-changes.sh`, `contract.sh`: the OpenAPI spec keeps its promises and declares 503 and query bounds.
- `capability-probes.sh`, `noop-reachable.sh`, `deadcode.sh`, `ruleguard-selftest.sh`: Go source guardrails.
- `migration-banned.sh`, `migration-prefixes.sh`, `migrations-append-only.sh`, `test-backend-migrate.sh`: migration rules and applying them to a test database.
- `mutate.sh`: mutation-tests the Go lines a change touched.
- `test-shard.sh` with `test-timings`: splits the Go packages over CI shards by their seconds, and runs the related ones on push.
