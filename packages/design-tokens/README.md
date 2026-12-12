`design-tokens` owns the design tokens: one source in the W3C Design Tokens format, built by Style Dictionary into the native output of each client.

## Source

`tokens/*.json` follow the [Design Tokens Format Module 2025.10](https://www.w3.org/community/reports/design-tokens/CG-FINAL-format-20251028/): `$type` and `$value`, a group's `$type` inherited by its tokens, references written `{group.token}`.

| File             | Holds                                                                          |
| ---------------- | ------------------------------------------------------------------------------ |
| `color.json`     | `color.light.*` and `color.dark.*`, the same names in both                     |
| `dimension.json` | `spacing`, `radius`, `size`, `borderWidth`, `sheetGrabber`                     |
| `typography.json`| `fontFamily` and `textStyle.<variant>.{fontFamily,fontSize,lineHeight,letterSpacing}` |
| `effects.json`   | `opacity`, `zLayer`, `shadow`                                                  |

Values are the 2025.10 object forms: a color is `{ colorSpace: "srgb", components, alpha, hex }`, a dimension is `{ value, unit: "px" }`, a shadow is one object of color, offsets, blur and spread. A line height is a dimension in px, because the apps set absolute line heights; the spec's composite `typography` type takes a unitless multiplier, so the type styles are groups of single tokens instead. The group is named `textStyle`, not `typography`, so the generated export does not share a name with the typed `typography` that `tokens.ts` builds from it.

The build refuses what it cannot render, naming the token: a color space other than `srgb`, a `hex` that disagrees with its `components`, a unit other than `px`, a `$type` with no output, and light and dark colors that define different names.

[Style Dictionary 5.8.0](https://styledictionary.com/info/dtcg/) reads the files with `usesDtcg: true`. Its docs say the 2025.10 format is not fully supported yet, so `src/transforms.mjs` converts the color, dimension and shadow objects itself and Style Dictionary does the loading, reference resolving and file writing. The `overrides` in `package.json` raise `glob` and `minimatch` past known advisories in Style Dictionary's dependencies; the dependency scan has no ignore list.

## Generated outputs

All three are committed and are never edited by hand.

| Output                                                      | For                                                                                          |
| ----------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `apps/expo/src/shared/ui/core/theme/tokens.generated.ts`     | The Expo app. `tokens.ts` re-exports it under the names the app already imports.             |
| `apps/web/src/generated/tokens.css`                         | The web app. Custom properties on `:root`, each color once as `light-dark(light, dark)`: the page follows the system scheme (`color-scheme: light dark`) unless `data-theme="light"` or `data-theme="dark"` forces one. |
| `packages/design-tokens/generated/swift/Tokens.swift`       | The future Swift app. `Tokens.Color.Dark.canvas`, `Tokens.Spacing._2xs` (a name that starts with a digit gets a leading underscore). Not yet compiled by any build. |

Font families are the Expo font asset names (`Inter_400Regular`), so a client must register fonts under those names. The files are in `fonts/`, one `<family>.ttf` per `fontFamily` token, each with its `<Typeface>-OFL.txt` beside it. The build fails when a font has no license text or a token names no file. The web app loads them through the `@fonts` Vite alias and the iOS project lists them under `UIAppFonts`.

## Change a token

1. Edit a file in `tokens/`.
2. Run `npm ci` once, then `npm run build` in `packages/design-tokens/`.
3. Commit the source and the three outputs together.

`npm run check` rebuilds into a temporary folder and fails when any committed output differs; `npm test` runs the package tests. Both run in `packages/design-tokens/checks/check.sh` at the push and ci tiers.

## File layout

(1) A class's methods live in the class body, in the file that declares the class; TypeScript has no other place for them, so no check exists (classes are rare here and nothing assigns to a `.prototype`). (2) A new file means a new reason to change, never a short function wanting a home. (3) Three or more source files in a folder sharing a name prefix (the first camelCase word of the name, up to the first `.` or `-`, case ignored and a leading `use` dropped; platform variants of one file count once, test files not at all) are a sub-module: give them a folder and name each file for what it does, or rename them by job; a prefix equal to the folder name is a stutter, so drop it. (4) Test files mirror source files: `x.test.ts` tests `x.ts`. `scripts/check/ts-layout.mjs` enforces 3 at zero over `apps/expo`, `apps/web`, `apps/dashboard` and `packages`; 1 is held by the language, 2 and 4 are review. The same four rules are in the README of each client and in the Go form in `apps/api/README.md`.
