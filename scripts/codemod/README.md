One-shot codemods that restructure the repo: each rewrites the tree once and does nothing on a tree it already rewrote.

- `move-api.sh` moves the Go API from its old folder to `apps/api`, drops the outer `internal/` so features sit at `apps/api/<feature>`, renames the Go module to `altune/api` and rewrites every import and path that named the old places (#4058). It leaves the result staged and fails on a dirty tree. `rewrite-paths.go` holds its rewrite rules; Go files change only in comment and string tokens, then gofmt re-sorts their imports.
- Rerun a codemod on a fresh `gitea/main` before a push, because other branches add paths while the move waits: `git reset --hard gitea/main`, `bash scripts/codemod/move-api.sh`, commit, then apply the hand fixes that follow it.
- Delete a codemod once its change has landed and no branch is waiting on it.

Each codemod has its test in `__tests__/`, run in CI by `scripts/check/checks/script-tests-codemod.sh`.
