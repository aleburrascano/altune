The iOS sideload releases: version, build, sign, package and publish the AltStore source, for the Expo app and for the native app (Altune Beta).

Both share one `apps.json` on the `altstore` branch and one set of scripts, told apart by environment:

- `release-ios.yml` (tag `v*`) builds the Expo app, `com.altune.app`, with the widget and its App Group. Every setting below keeps the default that gives this release.
- `release-ios-beta.yml` (tag `ios-beta-v*` or a manual run) builds `apps/ios`, `com.altune.app.native`, iOS 17, with no widget and no App Group. It stamps `MARKETING_VERSION` and `CURRENT_PROJECT_VERSION` (the run number) as `xcodebuild` build settings and never edits the project in the tree.

| Script                          | Settings (default)                                                                                                                                |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| `release-ios-version.sh`        | `TAG_PREFIX` (`v`); the version must be MAJOR.MINOR.PATCH                                                                                         |
| `release-ios-beta-build.sh`     | `VERSION`, `BUILD_NUMBER`, `PROJECT`, `SCHEME`                                                                                                    |
| `release-ios-package.sh`        | `IPA_NAME` (`Altune.ipa`), `SIGN_WIDGET`                                                                                                          |
| `release-ios-sign.sh`           | `SIGN_WIDGET` (`yes`; `no` signs the app and its frameworks ad hoc, no entitlements)                                                              |
| `release-ios-beta-verify.sh`    | `BUNDLE_ID`, `VERSION`, `BUILD_NUMBER`, `MIN_OS`: unzips the `.ipa`, reads `Info.plist`, checks `codesign -dvv`                                   |
| `update-altstore-source.mjs`    | `BUNDLE_ID` (`com.altune.app`), `MIN_OS` (`15.1`), `APP_NAME`, `APP_SUBTITLE`, `TAG_PREFIX`, `IPA_NAME`; finds the app by bundle id or appends it |
| `check-altstore-source.mjs`     | the app is listed once at the new version and every other app is unchanged                                                                        |
| `release-ios-publish-source.sh` | `SOURCE_LABEL` (`v$VERSION`)                                                                                                                      |

The two releases push the same branch, so do not run both at once. `update-source` in the Beta workflow takes the `altstore-source` concurrency group, which queues Beta runs only. A push rejected because the branch moved fails the job, and a rerun fixes it.

`release-ios-stamp.sh` is the Expo-only stamp of `app.json`. There are no over-the-air updates for the native app: each change is a new `.ipa` and an AltStore update.
