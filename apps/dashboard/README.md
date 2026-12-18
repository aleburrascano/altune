`apps/dashboard` is overseer's web UI (Vite and React), built into the overseer binary.

## Commands

No test here needs a database.

- Get `node_modules` from the repo root with `bash scripts/runner/worktree-deps.sh apps/dashboard`. This app uses npm and its own `package-lock.json`, never pnpm.
- Run these from `apps/dashboard`. Test what a change touches: `bash ~/.claude/bin/heavy.sh npx vitest related --run <file>`. One test file: `bash ~/.claude/bin/heavy.sh npx vitest run <file>`. All tests: `bash ~/.claude/bin/heavy.sh npm test`.
- Debug a test, without heavy.sh, which can send it to another machine: `npx vitest run --inspect-brk --no-file-parallelism <file>` waits for a debugger on port 9229.
- Typecheck: `bash ~/.claude/bin/heavy.sh npm run typecheck`.
- Lint: `npm run lint`, without heavy.sh. heavy.sh can send it to a runner without mise, where it fails with "mise is not installed".
- `npm run dev` serves the page at `/overseer/` with no data: it has no proxy, and the API it calls is the overseer binary's own.
- Typecheck, lint, tests and the bundle budget run in CI only (`checks/quality.sh`), so the hooks and `pnpm check` say nothing about them.

## File layout

(1) A class's methods live in the class body, in the file that declares the class; TypeScript has no other place for them, so no check exists (classes are rare here and nothing assigns to a `.prototype`). (2) A new file means a new reason to change, never a short function wanting a home. (3) Three or more source files in a folder sharing a name prefix (the first camelCase word of the name, up to the first `.` or `-`, case ignored and a leading `use` dropped; platform variants of one file count once, test files not at all) are a sub-module: give them a folder and name each file for what it does, or rename them by job; a prefix equal to the folder name is a stutter, so drop it. (4) Test files mirror source files: `x.test.ts` tests `x.ts`. `scripts/check/ts-layout.mjs` enforces 3 at zero over `apps/web`, `apps/dashboard` and `packages`; 1 is held by the language, 2 and 4 are review. The same four rules are in the README of each client and in the Go form in `apps/api/README.md`.
