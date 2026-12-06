One-shot codemods that restructure the repo: each rewrites the tree once and does nothing on a tree it already rewrote.

- `move-api.sh` moves the Go API from its old folder to `apps/api`, drops the outer `internal/` so features sit at `apps/api/<feature>`, renames the Go module to `altune/api` and rewrites every import and path that named the old places (#4058). It leaves the result staged and fails on a dirty tree. `rewrite-paths.go` holds its rewrite rules; Go files change only in comment and string tokens, then gofmt re-sorts their imports.
- `move-client.sh` moves the Expo client from `client/` to `apps/ios` and rewrites every path that named the old folder, including the relative paths inside the client that leave it. It leaves the result staged and fails on a dirty tree. `rewrite-client-paths.go` holds its rewrite rules; `docs/design-review/`, the generic fixture `scripts/check/__tests__/test-home.test.sh` and the golden file `apps/api/shared/music/testdata/identity_old_client_golden.json` (its `source` field records a historical path) are left alone.
- Rerun a codemod on a fresh `gitea/main` before a push, because other branches add paths while the move waits: `git reset --hard gitea/main`, `bash scripts/codemod/move-api.sh` (or `move-client.sh`), commit, then apply the hand fixes that follow it.
- Delete a codemod once its change has landed and no branch is waiting on it.

Each codemod has its test in `__tests__/`, run in CI by `scripts/check/checks/script-tests-codemod.sh`.
