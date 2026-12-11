`icons` owns which icon each feature shows: one semantic name per meaning, drawn natively by each platform.

## Source

`icons.json` maps a semantic name (lowerCamelCase, the meaning, not the picture) to the glyph of each platform:

```json
"play": { "ios": "play.fill" }
```

- `ios` is an SF Symbol name. SF Symbols are system images under the Apple SDK licence, so they are never copied into the repo or onto the web.
- The build refuses a name that is not lowerCamelCase or is a Swift keyword, an icon with no `ios` symbol, and two icons that use the same symbol.
- Sharing the meaning and not the drawing keeps iOS on native weights and Dynamic Type.

## Generated output

| Output                                                      | For                                                                         |
| ----------------------------------------------------------- | --------------------------------------------------------------------------- |
| `apps/ios/AltuneKit/Sources/AltuneIcons/Icon.swift`         | The iOS app. `Icon.play.systemName` is `"play.fill"`; `Icon.allCases` lists every icon. |

It is committed and never edited by hand. `npm run build` rewrites it, `npm run check` fails when it differs from a fresh build, and `npm test` runs the package tests. The `icons` check of `scripts/check` runs both.

## Using an icon

Swift code does not pass an SF Symbol name as a string. It writes `Image(systemName: Icon.play.systemName)`, or takes an `Icon` as a parameter. The ast-grep rule `no-sf-symbol-literal` fails on a string literal passed as `systemName:` or `systemImage:`. A new icon is one line in `icons.json` and a `npm run build`.
