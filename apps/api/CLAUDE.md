@README.md

Run these from `apps/api`, each through `bash ~/.claude/bin/heavy.sh`.

- Test one module: `go test -count=1 ./search/...`
- Every test that calls `shared/dbtest` needs Postgres. Without `INTEGRATION=1` it skips and the package still prints `ok`; `-v` shows `--- SKIP`.
- Run the database tests with `INTEGRATION=1 bash ~/.claude/bin/heavy.sh go test -count=1 ./search/...`. heavy.sh lends a migrated test database.
- CI runs `bash apps/api/scripts/test-shard.sh I/5` from the repo root: `go test -race -shuffle=on -count=1` with `INTEGRATION=1`. heavy.sh lends no database to this script, so set `DATABASE_URL` yourself. `--list I/5` prints a shard's packages.
- Build: `go build ./...`. Vet one module: `go vet ./search/...`
- Lint and format the lines you changed, from the repo root: `bash scripts/check/check-file.sh --tier commit <file>` and `bash apps/api/scripts/guardrails.sh fmt`.
