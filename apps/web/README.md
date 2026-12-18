`apps/web` is altune's own web client: React 18, TypeScript and Vite, a single-page app that Caddy serves. `deploy-web.yml` releases it to staging, then to prod.

## Plan

1. This scaffold: sign-in against `/auth/v1` in cookie mode, a signed-in shell with routing and an empty home, the generated API types and the client rules.
2. Feature by feature, port each screen into the feature named after its backend module (`search`, `library`, `playback`, `download`, plus `offline`, `settings`, `account`), with its tests.

Ported so far: `search` (the search page, and the track, album and artist pages; see `src/features/search/README.md`) and `library` (library tracks, albums and artists, and playlists; see `src/features/library/README.md`). `download` follows acquisition progress from the server event stream (the rail card and the phone strip, the downloads list and retry of a failed download; see `src/features/download/README.md`). `playback` is the player (queue, the player bar, the now playing panel, lyrics, playback speed, sleep timer, volume, shortcuts, Media Session, a local audio cache and early start; see `src/features/playback/README.md`). `account` is sign-in, sign-up, password reset, the email-link and Google OAuth callback pages, and sign-out (see `src/features/account/README.md`). `settings` is the theme, the player shortcuts switch, featured-artist resolving and clearing the search history; the theme and the switch are device-only (see `src/features/settings/README.md` and `src/shared/devicePrefs/README.md`). `offline` is not ported: a browser cannot pin audio files.

Colours, spacing, radii and type styles come from the design tokens: `packages/design-tokens` writes `src/generated/tokens.css`, `src/styles.css` imports it, and no file here names a colour (eslint fails a hex, `rgb()` or palette class). Its font families are named like `Inter_400Regular`, so `src/styles.css` registers `@font-face` under those names from the files in `packages/design-tokens/fonts/` through the `@fonts` Vite alias.

## Work on it

```sh
cd apps/web
npm ci
npm run dev
```

`npm run dev` serves on Vite's port. Set `ALTUNE_API_URL` to the API's origin, such as `https://api.example.com` (for example in `.env.local`; a path on it is dropped), to proxy `/auth`, `/v1` and `/health` to that API; without it the page has no API to talk to. The session cookie is `same-origin`, so the proxy is what makes sign-in work in development. The proxy also sets the request's `Origin` to the API's own origin, since the API refuses a cookie call whose `Origin` is another host. The refresh cookie is `Secure`, which a browser accepts over plain http only on `localhost`: open the dev server there, not on a LAN address.

| Command                               | What it does                                                                                                                                                                                                   |
| ------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `npm run typecheck`                   | `tsc --noEmit`                                                                                                                                                                                                 |
| `npm run lint`                        | eslint at zero warnings, with the client rules in `eslint.config.js`                                                                                                                                           |
| `npm test`                            | vitest and Testing Library, except the tests titled `a11y: ...`                                                                                                                                                |
| `npm run test:a11y`                   | axe-core over every screen, and the token contrast pairs                                                                                                                                                       |
| `npm run test:rules`                  | the tests of the lint rules and of `eslint.config.js`                                                                                                                                                          |
| `npm run format:check`                | biome check: format, import order and lint                                                                                                                                                                     |
| `npm run fallow:dead-code`            | dead code                                                                                                                                                                                                      |
| `npm run fallow:rules`                | module and part boundaries, duplication                                                                                                                                                                        |
| `npm run gen:wire`                    | rewrite `src/generated/wire.generated.ts` from `apps/api/openapi.json`                                                                                                                                         |
| `npm run build`                       | typecheck, then the production bundle in `dist/`                                                                                                                                                               |
| `npm run prove`                       | plant one break per gate in a throwaway copy, and fail if a gate misses it                                                                                                                                     |
| `npm run mutate -- <file,file>`       | plant small bugs in the files named and list those no test catches; minutes per file, so run it by hand on the module under review, never in CI                                                                |
| `npm run mutate:again -- <file,file>` | rerun `mutate` on the same file list, reusing results whose code and killing test did not change; for iterating only, since it misses a change outside a test body, so the result you keep comes from `mutate` |

`review-checks.json` names the gate that proves each item of the module review, so the review skips those items. `node scripts/dx/module-changes.mjs` (from the repo root) prints how far changes spread over modules.

Accessibility: axe-core at zero violations against WCAG 2.2 AA (tags `wcag2a`, `wcag2aa`, `wcag21a`, `wcag21aa`, `wcag22aa`; no disabled rule or baseline), in the `web accessibility (axe-core, WCAG 2.2 AA)` check (`npm run test:a11y`, the tests titled `a11y: ...`, each in its screen's own test file through `expectAccessible` in `testing/axe.ts`) over every screen (jsdom applies no stylesheet, so both theme runs see the same markup); native (iOS SwiftUI) needs a manual pass. Gaps: jsdom has no layout, so axe's `color-contrast` and `target-size` (WCAG 2.5.8, the only `wcag22aa` rule) cannot judge anything there and only a real browser or a manual pass covers them; `testing/__tests__/contrast.test.ts` stands in for text contrast by holding every text token pair `src/styles.css` draws at 4.5:1 in both themes, and non-text contrast (1.4.11: input borders, focus outline), gradients and overlays are not checked.

The `apps/web/*` checks (`apps/web/checks/`) run all of them in CI. The pre-push hook runs only the fast ones (`apps/web/checks/biome.sh`, `scripts/check/checks/web-feature-names.sh`, `apps/web/checks/wire-types.sh`); the rest run in CI only. `gen:wire:check` fails when the generated types are stale against the spec.

## Browsers

The token colours use CSS `light-dark()`, which needs Chrome 123, Firefox 120 or Safari 17.5. An older browser reads every colour variable as invalid and shows the page unthemed, in the browser's default colours; raise the build target or add a fallback if older Safari matters. The `@font-face` rules register each font at weight 400 under its own family name, so a bold element would be synthesised bold on top of an already bold face: use a token text style, not `<b>` or a bold class.

## The frame

`src/web/view/AppFrame.tsx` is the shell around every signed-in screen: the rail (brand, Search, Library and Settings, the playlists from `library`, the downloads card from `download`), the top bar (a search field that opens `/search?q=`, hidden where the screen has its own box, and the account menu with the email, Settings and Sign out), the main column, the now playing panel and player bar from `playback`, and on a phone the tab bar, the downloads strip and a floating mini player. The shared component styles (buttons, segments, pills, artwork placeholders, track table, cards, notices, menus, dialogs) and the shell layout are in `src/styles.css`, on the design tokens. Breakpoints: the panel is a drawer at 1180px and below, and the rail gives way to the tab bar with a full-screen panel at 760px and below. A frame state is checked in a real browser (layout, overflow, contrast, axe) by the harness kept with the redesign prototype; jsdom cannot see any of it.

## Where things are

`src/README.md` has the module shape and the rules; each module's own `README.md` says what it owns and what it must not do. Sign-in and the session are in `src/shared/auth` and `src/features/account`.

## File layout

(1) A class's methods live in the class body, in the file that declares the class; TypeScript has no other place for them, so no check exists (classes are rare here and nothing assigns to a `.prototype`). (2) A new file means a new reason to change, never a short function wanting a home. (3) Three or more source files in a folder sharing a name prefix (the first camelCase word of the name, up to the first `.` or `-`, case ignored and a leading `use` dropped; platform variants of one file count once, test files not at all) are a sub-module: give them a folder and name each file for what it does, or rename them by job; a prefix equal to the folder name is a stutter, so drop it. (4) Test files mirror source files: `x.test.ts` tests `x.ts`. `scripts/check/ts-layout.mjs` enforces 3 at zero over `apps/web`, `apps/dashboard` and `packages`; 1 is held by the language, 2 and 4 are review. The same four rules are in the README of each client and in the Go form in `apps/api/README.md`.
