`strings` owns the words a user reads: one JSON source per area, built into a TypeScript module for the web app and a Swift enum for the iOS app, so a wording change is one edit that both apps pick up in the same commit.

## Source

`en/<area>.json` holds one flat object of key to text. The area is the file name and the first segment of every key in it.

```json
{
  "library.delete.action": "Delete",
  "library.delete.confirm.title": { "text": "Delete {title} from your library?", "args": { "title": "string" } },
  "library.songs.count": { "one": "{count} song", "other": "{count} songs", "args": { "count": "int" } },
  "player.lyrics.line.hint": { "text": "Seeks playback to this line", "platforms": ["ios"], "why": "VoiceOver hint; web has no hint role" }
}
```

A key is `<area>.<subject>[.<subject>].<role>`: three to five lower camelCase segments, the last one a role from `title body action label hint placeholder count status confirm empty failed`. `label` and `hint` are accessibility text only. A key names the meaning, never the widget or the platform.

A value is a string, or an object with `text`, or `one` and `other` for a plural, plus `args` (`string` or `int`), and `platforms` with a `why` for a key only one platform has a use for. A plural needs an int `count` and picks `one` when it is 1. A placeholder is `{name}`; no text carries markup.

All text is in this one place, so a new string copies the wording of its neighbours. The word users see is "song" (code keeps `Track`), and the offline actions say "Save offline", "Remove from offline" and "Saved offline".

The build refuses, naming the key: a key outside the grammar or in the wrong file, a role outside the list, a placeholder that is not in `args` or an arg the text does not use, an arg type other than `string` or `int`, a plural without `one`, `other` and an int `count`, `platforms` without a `why`, a key that is also a group, a key written twice, and a segment or arg name that Swift reserves.

## Outputs

Both are committed and never edited by hand.

| Output                                                         | Shape                                                                                                      |
| -------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `apps/web/src/generated/strings.ts`                            | `strings.library.delete.confirm.title({ title })`; a plain key is a string constant                        |
| `apps/ios/AltuneKit/Sources/AltuneStrings/Strings.swift` and `Strings+<Area>.swift` | `Strings.Library.Delete.Confirm.title(title:)`; one file per area (split again past 300 lines), each group an `extension` so nothing nests deeper than SwiftLint allows; the `AltuneStrings` target has no dependency, so cores can use it |

The build pipes each Swift file through `swift format` with `apps/ios/.swift-format`, so the output passes `swift-format` and SwiftLint with no exclusion. A text too long for a line is written as a multi-line literal with `\` continuations. This needs the Swift toolchain (`~/.local/share/swiftly` is found without setup).

## Checks

`packages/strings/checks/check.sh` runs all three at the push and ci tiers:

- `npm run check` rebuilds in memory and fails when a committed output differs from the source.
- `npm run usage` fails when a key is used by neither app, by one app without `platforms`, or by an app `platforms` does not list. It scans `apps/web/src` for `strings.library.delete.action` and `apps/ios` for `Strings.Library.Delete.action`, outside tests and generated files, so a key is always read by its full path (rule `strings-static-access` bans an alias, a destructure and an index on web).
- `npm test` runs the package tests.

`no-ui-literal` in `tools/ast-grep/rules/` fails a hard-coded user-facing literal in the files named in its `files:`. Each migration PR adds the files it moved, at zero hits, so the scope grows until it covers all of `apps/web/src`, `apps/ios/Altune` and `AltuneKit/Sources`.

## Change a text

1. Edit `en/<area>.json`.
2. Run `npm run build` in `packages/strings/`.
3. Commit the source and both outputs together.
