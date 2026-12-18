@README.md

- Get `node_modules` from the repo root with `bash scripts/runner/worktree-deps.sh apps/dashboard`. This app uses npm and its own `package-lock.json`, never pnpm.
- Run these from `apps/dashboard`. Test what a change touches: `bash ~/.claude/bin/heavy.sh npx vitest related --run <file>`. All tests: `bash ~/.claude/bin/heavy.sh npm test`.
- Typecheck: `bash ~/.claude/bin/heavy.sh npm run typecheck`.
- Lint: `npm run lint`, without heavy.sh. heavy.sh can send it to a runner without mise, where it fails with "mise is not installed".
- Typecheck, lint, tests and the bundle budget run in CI only (`checks/quality.sh`), so the hooks and `pnpm check` say nothing about them.
