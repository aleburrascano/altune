@README.md

- Get `node_modules` from the repo root with `bash scripts/runner/worktree-deps.sh apps/web`. This app uses npm and its own `package-lock.json`, never pnpm.
- Run these from `apps/web`, each through `bash ~/.claude/bin/heavy.sh`.
- Test what a change touches: `npx vitest related --run <file>`. It is the fastest targeted run.
- Typecheck: `npm run typecheck`. Lint one file: `npx eslint <file>`. Lint all: `npm run lint`.
- Lint, typecheck, tests and accessibility run in CI only (`tiers="ci"` in `checks/`), so the hooks and `pnpm check` say nothing about them. Run the targeted ones above for what you changed, and let CI run the rest.
