`apps/web` is altune's own web client: React 18, TypeScript and Vite, a single-page app that Caddy serves. `deploy-web.yml` releases it to staging, then to prod.

`src/README.md` has the module shape and the client rules. There is no `offline` feature, because a browser cannot pin audio files.

## Commands

No test here needs a database.

- Get `node_modules` from the repo root with `bash scripts/runner/worktree-deps.sh apps/web`. This app uses npm and its own `package-lock.json`, never pnpm.
- Run these from `apps/web`, each through `bash ~/.claude/bin/heavy.sh`, unless the line says without it.
- Run it, without heavy.sh, where it would hold a slot for as long as it runs: `npm run dev`, with `ALTUNE_API_URL` set as below.
- Test what a change touches: `npx vitest related --run <file>`. It is the fastest targeted run. One test file: `npx vitest run <file>`.
- Debug a test, without heavy.sh, which can send it to another machine: `npx vitest run --inspect-brk --no-file-parallelism <file>` waits for a debugger on port 9229.
- `npm test` leaves out the tests titled `a11y: ...`; `npm run test:a11y` runs those. `npm run test:rules` tests the lint rules.
- Typecheck: `npm run typecheck`. Lint one file: `npx eslint <file>`. Lint all: `npm run lint`.
- Without heavy.sh, which can send them to a runner without mise, where they fail with "mise is not installed": `npm run format:check` checks format, import order and lint, and `npm run gen:wire` rewrites the API types after a change to `apps/api/openapi.json`. Commit what it rewrites.
- Dead code: `npm run fallow:dead-code`. Module and part boundaries, and duplication: `npm run fallow:rules`.
- `npm run prove` plants one break per gate and fails if a gate misses it. `review-checks.json` names the gate that proves each item of the module review, so the review skips those items.
- `npm run mutate -- <file,file>` lists the planted bugs no test catches. It takes minutes per file, so run it by hand on the module under review, never in CI. `npm run mutate:again -- <file,file>` reuses earlier results and misses a change outside a test body, so keep only the result of `mutate`.
- How far changes spread over modules, from the repo root: `node scripts/dx/module-changes.mjs`.
- Lint, typecheck, tests and accessibility run in CI only (`tiers="ci"` in `checks/`), so the hooks and `pnpm check` say nothing about them. Run the targeted ones above for what you changed, and let CI run the rest.

## The dev server

Set `ALTUNE_API_URL` to the API's origin, such as `https://api.example.com` (for example in `.env.local`; a path on it is dropped), to proxy `/auth`, `/v1` and `/health` to that API; without it the page has no API to talk to. The session cookie is `same-origin`, so the proxy is what makes sign-in work in development. The proxy also sets the request's `Origin` to the API's own origin, since the API refuses a cookie call whose `Origin` is another host. The refresh cookie is `Secure`, which a browser accepts over plain http only on `localhost`: open the dev server there, not on a LAN address.

## What the tests cannot see

Accessibility is held at zero violations against WCAG 2.2 AA over every screen, with no disabled rule or baseline. jsdom applies no stylesheet and has no layout, so these need a real browser or a manual pass:

- axe's `color-contrast` and `target-size` (WCAG 2.5.8). `testing/__tests__/contrast.test.ts` stands in for text contrast by holding every text token pair `src/styles.css` draws at 4.5:1 in both themes.
- Non-text contrast (1.4.11: input borders, focus outline), gradients and overlays, which nothing checks.
- The layout and overflow of the frame around every screen (`src/web/view/AppFrame.tsx`).

## Browsers

The token colours use CSS `light-dark()`, which needs Chrome 123, Firefox 120 or Safari 17.5. An older browser reads every colour variable as invalid and shows the page unthemed, in the browser's default colours; raise the build target or add a fallback if older Safari matters. The `@font-face` rules register each font at weight 400 under its own family name, so a bold element would be synthesised bold on top of an already bold face: use a token text style, not `<b>` or a bold class.

## File layout

(1) A class's methods live in the class body, in the file that declares the class; TypeScript has no other place for them, so no check exists (classes are rare here and nothing assigns to a `.prototype`). (2) A new file means a new reason to change, never a short function wanting a home. (3) Three or more source files in a folder sharing a name prefix (the first camelCase word of the name, up to the first `.` or `-`, case ignored and a leading `use` dropped; platform variants of one file count once, test files not at all) are a sub-module: give them a folder and name each file for what it does, or rename them by job; a prefix equal to the folder name is a stutter, so drop it. (4) Test files mirror source files: `x.test.ts` tests `x.ts`. `scripts/check/ts-layout.mjs` enforces 3 at zero over `apps/web`, `apps/dashboard` and `packages`; 1 is held by the language, 2 and 4 are review. The same four rules are in the README of each client and in the Go form in `apps/api/README.md`.
