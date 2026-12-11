`icons` owns which icon each feature shows: one semantic name per meaning, drawn natively by each platform.

## Source

`icons.json` maps a semantic name (lowerCamelCase, the meaning, not the picture) to the glyph of each platform:

```json
"play": { "ios": "play.fill", "svg": "play.svg" }
```

- `ios` is an SF Symbol name. SF Symbols are system images under the Apple SDK licence, so they are never copied into the repo or onto the web.
- `svg` is a file in `svg/`: a [Lucide](https://lucide.dev) drawing, committed as a file (the npm package is not a dependency). Two icons may share one file when the iOS pair differs only by a fill, as `favorite` and `favoriteFilled` do.
- The build refuses a name that is not lowerCamelCase or is a Swift keyword, an icon missing either platform, two icons that use the same SF Symbol, an `svg` that does not exist, an svg file no icon uses, and a missing `LICENSE`.
- Sharing the meaning and not the drawing keeps iOS on native weights and Dynamic Type.

## Licence

The svg files are Lucide's, at release 1.89.0, copied unchanged. `LICENSE` is Lucide's own file and must stay beside them: it holds the ISC licence for Lucide and the MIT licence for the icons derived from Feather, such as `check`, `chevron-down`, `circle`, `search` and `trash`. The build fails if it is missing. To take a newer drawing, copy the file from the Lucide release into `svg/` and the `LICENSE` of that release over this one.

An svg must be the plain Lucide form: a 24 by 24 viewBox, a 2 wide round stroke in `currentColor`, and only self-closing `circle`, `ellipse`, `line`, `path`, `polygon`, `polyline` and `rect` with plain attribute values. The build refuses anything else, so a drawing cannot bring a script or a link into the web app.

## Generated outputs

| Output                                                      | For                                                                         |
| ----------------------------------------------------------- | --------------------------------------------------------------------------- |
| `apps/ios/AltuneKit/Sources/AltuneIcons/Icon.swift`         | The iOS app. `Icon.play.systemName` is `"play.fill"`; `Icon.allCases` lists every icon. |
| `apps/web/src/generated/icons.ts`                           | The web app. `IconName` and `ICON_SHAPES`, the shapes of each icon, drawn by `<Icon name>` in `apps/web/src/shared/icons`. |

Both are committed and never edited by hand. `npm run build` rewrites them, `npm run check` fails when either differs from a fresh build, and `npm test` runs the package tests. The `icons` check of `scripts/check` runs both.

## Using an icon

Swift code does not pass an SF Symbol name as a string. It writes `Image(systemName: Icon.play.systemName)`, or takes an `Icon` as a parameter. The ast-grep rule `no-sf-symbol-literal` fails on a string literal passed as `systemName:` or `systemImage:`. Web code writes `<Icon name="play" />`, and a name that is not in `icons.json` does not compile. A new icon is one line in `icons.json`, its svg file if it needs a new drawing, and `npm run build`.
