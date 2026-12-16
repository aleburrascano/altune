Each folder under `features/` and `shared/` is one module, and its folder says its role. The first line of a module's `README.md` says what it owns.

- `features/<name>/` is a feature. It imports only shared modules, never another feature, so each one can change alone. A feature takes the name of the backend module that owns its data (`search`, `download`, `library`, `playback`), plus the device-only `offline`, `settings` and `account`. `scripts/check/feature-names.sh` fails in the check runner for any other folder. A screen that spans modules belongs to the module whose data it shows, so a new screen never makes a new feature.
- `shared/<name>/` is shared. Any module may import it, and it imports only other shared modules.
- `web/` is the app. It builds every module, fills each port with its adapter (`wiring/`), and draws the routes and the frame around every screen (`view/`). Only it reads `import.meta.env`, and it passes the values down. `main.tsx` is the entry: it finds `#root` and calls `mount`.
- `generated/` holds what a generator writes: `wire.generated.ts`, the request and response types from `apps/api/openapi.json` (`npm run gen:wire`), `tokens.css`, the design tokens written by `packages/design-tokens`, and `strings.ts`, the words a user reads, written by `packages/strings` and read as `strings.area.subject.role`. Never edit it by hand; the check runner fails when it is stale.

Code reaches another module only through its door, `index.ts`. Inside a feature or shared module, every file but the door sits in one of five parts:

- `core/`: the rules and their types, as plain functions. It imports only `core/` and `ports/`, and no package but `@tanstack/react-query`.
- `ports/`: the interfaces `core/` or `shell/` need, which adapters fill. It imports only `core/` and `ports/`, and the same package.
- `shell/`: connects the core to the ports and adapters. It imports `core/`, `ports/`, `adapters/` and `shell/`, and the same package.
- `view/`: the screens, components and the hooks they use. It is the only part that imports `react`, `react-router-dom` or draws JSX. It imports `core/`, `ports/` and `view/`. A screen never imports the network layer: no `adapters/`, no `createAuthClient` or `appAuthParts`, no `@shared/apiClient`. A component takes plain props, and the screen that has the data hands it down.
- `adapters/`: the only part that does I/O: `fetch`, storage, timers and every package that is neither pure nor UI. It imports `core/`, `ports/` and `adapters/`, and never the UI framework.

Tests sit in a `__tests__/` folder. A test reaches the parts of its own module directly, other modules only through the doors its module may import, and helpers through `@testing/` (`apps/web/testing/`). It hands the module its fakes through the module's `create*(deps)` door and never patches what the module imports: no `vi.mock`, `vi.doMock` or `vi.spyOn`. A test never waits on the real clock: `setTimeout`, `setInterval` and `node:timers` are lint errors in it. It flushes with `flushPromises` from `@testing/flushPromises`, waits with `waitFor` or `findBy*`, or runs `vi.useFakeTimers()` and advances time. A wire shape in a test comes from a factory in `@testing/factories`, never a literal. The helpers in `apps/web/testing/` are test code, so the rules that exempt tests exempt them too.

What a status means lives in `@shared/failure`: code never compares an HTTP status to a bare number, it asks `kindOfStatus(status)` or uses a named `HTTP_*` constant.

The server owns the rules: what matches, what counts as the same track, and how a list is ordered. The client reads the fields and the `sort` parameter the server sends and shows what it gets: no `localeCompare`, `normalize`, or a `sort` that is not a numeric subtraction.

| Rule                                                                                                                                                             | Checked by                                                                                        |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| Module imports and doors                                                                                                                                         | fallow, `apps/web/fallow/modules.json`                                                            |
| Part imports, every file in a part, no `fetch` outside adapters                                                                                                  | fallow, `apps/web/fallow/parts.json`                                                              |
| No `as` cast (`as const` and a brand's own constructor aside)                                                                                                    | eslint, `local/no-type-assertions`                                                                |
| An object shape is an `interface`, a union or intersection is a `type`; arrays in are `readonly T[]`; generated wire types have only `readonly` properties       | eslint, `consistent-type-definitions`, `local/readonly-array-inputs`, `local/readonly-properties` |
| No duplicated code                                                                                                                                               | `fallow dupes`                                                                                    |
| No module-level `let` or mutable `Map`, `Set` or `WeakMap`                                                                                                       | eslint, `noModuleLevelState`                                                                      |
| Packages and JSX per part, screens never import the network layer, tests through doors, no patching, no `import.meta.env` outside `web/`, no `Promise.race`      | eslint, `apps/web/eslint.config.js`                                                               |
| Wall clock only through `wallNow()`, HTTP only from an `adapters/http` home, no `catch` that drops its error, every `switch` exhaustive                          | eslint, `apps/web/eslint.config.js`                                                               |
| The `Authorization` header only in `@shared/apiClient` (and `@shared/auth` for the auth server), so every API call shares one token, correlation id and deadline | eslint, `local/one-home-per-effect`                                                               |
| A browser global or a package works only in the files `apps/web/eslint/capabilityHomes.js` lists for it. A new one fails until it has a home there, and it moves to `shared/` when a second module needs it | eslint, `local/listed-capabilities` |
| The server owns match and sort                                                                                                                                   | eslint, `rulesComeFromTheServer`                                                                  |
| No raw `<button>` or `onClick` outside `shared/actions` (every control is counted)                                                                               | eslint, `local/controls-through-actions`                                                          |
| No hand-written wire shape in a test                                                                                                                             | eslint, `local/no-handwritten-wire-literals`                                                      |
| No hard-coded colour: colours come from the design tokens                                                                                                        | eslint, `noHardCodedColours`                                                                      |

Every rule is an error at zero: no baseline, allowlist, path ignore or off switch, and `noInlineConfig` makes an `eslint-disable` comment a no-op. The check runner runs them all (`bash scripts/check/run.sh push`).

Dynamic: the clients draw their own screens, so the API carries no layout field (`layout`, `screen`, `component`, `widget`, `template`, `ui`, `view`, `blocks`). A field that must stay is listed here as `Schema.field` with the reason.

| Field | Why |
| ----- | --- |
