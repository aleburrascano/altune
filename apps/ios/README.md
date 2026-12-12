`apps/ios` is the native iOS app (SwiftUI) that will replace the Expo app in `apps/expo`: the Xcode project holds the screens, and the Swift package `AltuneKit` holds the logic.

Nothing under this folder names its own path. The places that name `apps/ios` for this app are `apps/ios/scripts/app.pin` (the one place scripts read it from), the `inputs` lines of `apps/ios/checks/`, the `ios` flag of `scripts/check/changes.sh`, and this README.

## Layout

- `AltuneKit/`: the Swift package. Swift 6 language mode, strict concurrency, iOS 17 and macOS 14. Every module builds and tests on Linux, so nothing in it imports SwiftUI, Security or AVFoundation.
  - `AltuneShared`: the failure kind of an HTTP status, and the `WallClock` port.
  - `AltuneStrings`: the words a user reads, `Strings.Area.Subject.role`, written by `packages/strings` into `Strings.swift`. It has no dependency, so a core can import it. A view or core never writes a user-facing literal.
  - `AltuneAPI`: the client generated from `apps/api/openapi.json` (see below), plus the bearer-token middleware.
  - `AltuneAuth`: who is signed in. See `AltuneKit/Sources/AltuneAuth/README.md`.
  - `AltuneAuthTesting`: the in-memory session store, the fake auth server, the manual clock, `SessionStoreContract` and `VerifierStoreContract`, the suites every `SessionStore` and `VerifierStore` must pass. The package tests and the app tests both use them.
  - `AltuneNetworking`: the `URLSession` transport the client uses, with the 10 second timeout the Expo client has.
  - `AltuneIcons`: the `Icon` enum, generated from `packages/icons/icons.json`. Screens write `Icon.play.systemName`, never a string literal as `systemName:` or `systemImage:`; the ast-grep rule `no-sf-symbol-literal` fails on one.
- `Altune/`: the app target (folder-synchronized, so a file added here is in the target). It holds the screens, the Keychain adapters (session and PKCE verifier, the verifier so that an email link opened after a relaunch still works), the `ASWebAuthenticationSession` adapter for Google, the observable `AuthModel` and the composition root in `App/AltuneApp.swift`.
- `Config/Altune-Info.plist`: the URL type the generated Info.plist cannot express. The app's auth links use the scheme `altune-native` (`AppConfig.authLinkScheme`), not `altune`, so that with the Expo app also installed iOS never sends one app's link to the other. The API must list `altune-native://**` in `AUTH_REDIRECT_ALLOW_LIST` (see `apps/api/deploy/auth/*.env.example`), or sign-up, reset and Google links fall back to the site.
- `Altune/Screens/<Feature>/` holds one stub file per feature (`Search/DiscoverScreen`, `Library/LibraryScreen`, `Downloads/DownloadsBar`, `Player/MiniPlayerView`, `Settings/SettingsScreen`); `SignedInShell` is the tab bar (Discover, Library, Settings, as in the Expo app) with `ActivityDock`, the downloads bar and mini-player slot, above it. A feature PR replaces file bodies only. `App/AppComposition.swift` is the composition root.
- The player: `Altune/Playback/` holds the three device adapters (`AVPlayerEngine` for the `PlayerEngine` port, `AudioSessionBridge` for interruptions and route changes, `NowPlayingCenter` for the lock screen and remote commands) and `SessionCoordinator`, which starts and resets the player and telemetry as people sign in and out. `Altune/Screens/Player/` is the mini player, the full player and its queue, lyrics and options sheets. Background audio is `UIBackgroundModes` in `Config/Altune-Info.plist`. `Altune/Telemetry/` is the app's telemetry: `AppTelemetry` (the outbox on disk, the 5 second transport, the flush before the app suspends) and `.screenView(route)`. The code that can be tested without a device is in `AltuneKit` (`AltunePlayback`, and `AltunePlayerWiring`, which connects search, the player and telemetry). The lock screen, interruptions and headphone buttons can only be proved on a device.
- Offline downloads: `Altune/Offline/` holds `OfflineComposition` (the `DiskFileStore` in Application Support, a download url book of its own, `URLSession`), `OfflineControls` (the observable the screens read: a track's state, the save and remove actions, the stats and the alert), `OfflineSession` (sign-in loads the person's files, sign-out wipes them, the app coming forward reconciles, the server's audio-replaced event downloads the track again), `SavedGlyphView` and `.offlineAlerts()`. `PlaybackFeature(localAudio:)` is the same service, so a saved track plays from disk. The card and the remove-all row are `Screens/Settings/DownloadsCard.swift`; the track menu, the selection bar and the playlist menu offer the save. The words are the Expo app's ("Download", "Remove download", never "pin"), kept in `AltuneOffline/Core/OfflineCopy.swift`. With no usable Application Support folder the whole feature is off.
- `../../packages/design-tokens/fonts/`: the Plus Jakarta Sans and Inter weights the tokens name, with their OFL licenses. The Xcode project references them by relative path, copies them into the bundle and `Config/Altune-Info.plist` lists them under `UIAppFonts`. `Theme/FontRegistry.swift` maps each token family to its PostScript name.
- `AltuneUITests/`: `SmokeTests`, the few XCUITest flows that prove real navigation (launch to the tab bar and switch tabs, the sign-in fields, the full player, one deep link). Each test launches the app, which costs 10 to 55 seconds on a CI runner, so this folder stays small: a screen does not get a UI test, it gets a capture (below).
- `AltuneTests/`: the app's tests: the Keychain stores against `SessionStoreContract` and `VerifierStoreContract`, `AuthModel` and its account and link flows, and in `Captures/` the screen captures.
- `Altune.xcodeproj`: a plain Xcode project, no generator. The colours and type come from `packages/design-tokens/generated/swift/Tokens.swift`, which the project references and never copies; `npm run build` in `packages/design-tokens` rewrites it.

Modules mirror the backend modules, as the Expo `features/` do (`apps/expo/src/README.md`): a new feature takes the name of the backend module that owns its data (`search`, `library`, `download`, `playback`), as a target in `AltuneKit` with `Core/`, `Ports/`, `Shell/` and `Adapters/` folders. Only `AltuneAuth` exists today.

## The client rules

They apply to this app exactly as to the Expo app.

- Screens never call the network. A view takes plain values and closures; `AuthModel` calls `AuthService`, which calls the `AuthServer` port.
- The rules come from the server: what matches, what is owned, what comes first. The client shows what it gets. It words failures (`AuthFailure.userMessage`) and never derives identity or ordering.
- A rule is a plain function in a package module, tested on Linux. A view only renders.
- Parse at the boundary: `SignInDraft.request()` returns a `SignInRequest` or nothing, and the generated response types become `Session` once, in the adapter.
- A fake has a contract test: `SessionStoreContract` runs against `InMemorySessionStore` in the package and against `KeychainSessionStore` on the simulator, and `VerifierStoreContract` does the same for `InMemoryVerifierStore`, `MemoryVerifierStore` and `KeychainVerifierStore`.
- Tests use the clock, the server and the store through their ports and never wait on real time.
- No comments in code; a name or a test says it.

## The API client

The client is generated by the `swift-openapi-generator` command line tool and committed in `AltuneKit/Sources/AltuneAPI/Generated`, the way `packages/design-tokens/generated/swift` is. It is not a build plugin: a cold `xcodebuild` (no restored build products, which is every CI run after a source change) never ran the plugin's generate command and failed with "Build input files cannot be found" (runs 48638091652 and 48656041197), so the build now compiles plain Swift files and no `xcodebuild` flag for plugins is needed. The generator is pinned in `Tools/OpenAPIGenerator/Package.swift`, a separate manifest, so the app's package graph and Xcode builds do not fetch or build it.

- `AltuneKit/Sources/AltuneAPI/openapi.json` is a link to `apps/api/openapi.json`, not a copy.
- `openapi-generator-config.yaml` lists the paths the client generates. A feature adds its paths to the filter when it first calls them.
- After a spec or filter change, run `bash apps/ios/scripts/openapi-generate.sh` and commit the files it rewrites. The generated files are left out of `swift format` and SwiftLint, because generated code does not follow the app's style; the `apps/ios/checks/api.sh` check is what holds them.
- `bash apps/ios/scripts/checks.sh api` (the `apps/ios/checks/api.sh` check) fails when the link is missing or points elsewhere, when a filtered path is no longer in the spec, or when the committed `Generated` files differ from a fresh generation, and lists the files that differ. A backend change that removes or reshapes an operation fails the build of the adapter that uses it.
- The generated enums are closed. A new `Kind` error code or identity provider in the spec changes the generated code at the next build, but an app already released fails to decode a reply that carries a value it does not know, and reports it as an unreadable reply. Add such values to the spec in a release that apps can read first.

## Build and test on Linux

```bash
. ~/.local/share/swiftly/env.sh
cd apps/ios/AltuneKit
swift build -Xswiftc -warnings-as-errors
swift test -Xswiftc -warnings-as-errors
```

The checks `apps/ios/checks/build.sh`, `format.sh`, `lint.sh` and `api.sh` run the same, all at zero. All four run in CI only, not in the pre-push hook:

- `build.sh`: `swift build` and `swift test` with warnings as errors.
- `format.sh`: `swift format lint --strict` on every tracked `.swift` file of the app, with `.swift-format`.
- `lint.sh`: SwiftLint `--strict` on the same files, with `.swiftlint.yml`. The pinned binary installs with `bash apps/ios/scripts/swiftlint-install.sh`. It is the static Linux build, which has no SourceKit, so the few rules that need SourceKit (for example `unused_import`) do not run; every other rule does.
- `api.sh`: the check above.

SwiftLint runs the default rules plus a few opt-in ones, with one rule off: `trailing_comma`. `swift format` writes trailing commas in multi-line collections and SwiftLint forbids them by default, so the two cannot both pass; `swift format` owns commas.

Only the Swift toolchain, SwiftLint and the packages in `AltuneKit/Package.swift` are used. `.build/` stays inside this folder and is ignored by git.

## Build and test on an iOS simulator

CI builds and tests the app on an iOS simulator on a GitHub-hosted `macos-26` runner, with the Xcode that image provides. On a Mac, run:

```bash
bash apps/ios/scripts/xcodebuild.sh
```

It runs `xcodebuild build-for-testing` and `xcodebuild test-without-building` of the `Altune` scheme on the newest iPhone simulator, ad-hoc signed (no certificate or team; the simulator Keychain refuses an unsigned app with error -34018), and exits 1 with the end of the log on any failure. The simulator boots in the background while the app builds, and the tests start only once `simctl bootstatus` says it is ready (an earlier version booted after the build because booting during it was measured to slow the 3-core runner's build 2 to 5 times; the job prints both numbers, so a regression shows). Each phase prints its seconds, then `apps/ios/scripts/timing-summary.sh` prints the build timing summary and the slowest tests and suites.

`--shard K/N` runs one of N parts that together cover every test: shard 1 runs all of `AltuneTests`, and the `AltuneUITests` methods (found by scanning the Swift sources, so a new smoke test joins a shard with no list to edit) are dealt out one by one, round robin from shard 1. The last shard also runs every UI test that no other shard names, so a test the scan misses still runs. CI runs one job and no shard (the repo's limit is 5 concurrent macOS jobs).

The `ios-simulator` job in `.github/workflows/pr-checks.yml` runs it for a pull request that touches `apps/ios/`, `packages/design-tokens/`, `packages/strings/`, `apps/api/openapi.json`, or that job's own workflow and scripts (the `ios` flag of `scripts/check/changes.sh`); otherwise the job is skipped. It is part of the required `github / pr-checks`, and caches two things. The SwiftPM dependency checkouts are keyed by Xcode version, `Package.resolved`, `Package.swift` and the pbxproj, with a fallback to an older key. The build products (`DerivedData/Build` and `ModuleCache.noindex`) are keyed by the Xcode version and a hash of everything under `apps/ios` except `DerivedData`, the generated tokens, the OpenAPI spec and `xcodebuild.sh`, with no fallback, so they are restored only for exactly the sources that built them: a restored build can never shadow a changed source (a stale cache once linked callers against the old `PlaybackFeature.init`, run 48634281315 of #4313), at the price of a full build on every changed push.

### Screen captures

Every screen is drawn in the process of the hosted unit tests (`AltuneTests`), not by launching the app, so a capture costs about a second instead of a 10 to 55 second launch, and the cost of a new screen does not grow the CI job. `Captures/ScreenStage.swift` puts a SwiftUI view in a `UIHostingController` in a window the size of the simulator's iPhone screen, at scale 2, with the light or dark appearance set on the window and on `\.colorScheme`. It waits until the picture stops changing (and until the screen's own `ready` condition holds), then draws the window with `drawHierarchy`, which renders `List`, `NavigationStack`, sheets and `MPVolumeView` that SwiftUI's `ImageRenderer` cannot. `CaptureTestCase.capture(_:make:)` does this once in light and once in dark, and attaches each picture as `<name>-light` and `<name>-dark`. `xcodebuild-ios.sh` exports the attachments into `Results/screens/shard-K-of-N` inside DerivedData, and the job uploads that folder as the `ios-screens` artifact of the run, so the app's look can be seen without a Mac. A run that exports no captures fails.

To capture a new screen, add a test method to a class in `AltuneTests/Captures/` (or a new `CaptureTestCase` subclass), build the screen with the same fixtures the app runs on, and return it as a `Shot`:

```swift
func testCapturesTheThingScreen() async throws {
    try await capture("thing") { _ in
        let services = CaptureFixtures.services(playing: true)
        return Shot(ThingScreen().appEnvironment(services), ready: { CaptureFixtures.isPlaying(services) })
    }
}
```

- `CaptureFixtures.services(_:playing:downloads:offline:)` is `AppComposition.makeServices` on the Debug-only fakes (`ALTUNE_UI_FIXTURE`, `ALTUNE_UI_PLAYER`, `ALTUNE_UI_DOWNLOADS`, `ALTUNE_UI_OFFLINE`: `off`, `empty`, `mixed`, `saved` or `full`; the in-memory servers of `AltuneAuthTesting`, `ScreenFixtures` of `AltuneSearchTesting`, `LibraryScreenFixtures` of `AltuneLibraryTesting`, `DownloadFixtures`), so no backend is needed and a capture cannot show a state the app cannot reach. Put a new feature's fixture where the existing ones are and add a parameter here.
- `.appEnvironment(services)` is the one place that injects the player, lyrics, presentation, telemetry, palette, downloads, offline controls and library invalidator. `AltuneApp` uses it too, so a capture and the app cannot drift. A screen that needs a new environment value gets it there.
- Drive the screen to its state through its model (`await model.submit(...)`, a link handed to `AuthModel.handle(url:)`, `DownloadsService.retry`), not by tapping. When a screen keeps its state private, give its initializer a defaulted parameter for it, as `SignedInShell(initialTab:)`, `DiscoverTab(model:path:)`, `SignUpFlow(awaitingConfirmation:)` and `DownloadsSheet(shownRefusals:)` do.
- Render a sheet's content as the root, not through its presentation. Pass `ready` when the screen loads, so the picture is not taken while it still says "Loading". Pass `settling: .moving` for a screen that never stops animating (the downloads bar pulses, a row that is still saving shows a spinner, as the search fixtures do), which takes the picture after a second; a `.still` screen that has not stopped changing after 6 seconds is taken as it is.
- Never wait on a fixed time or tap through the UI to reach a state. A flow that needs real navigation is a smoke test in `AltuneUITests/SmokeTests.swift`, and there are only a few of them on purpose.
- The captures are for a person to review, not pixel-diff assertions: a test fails when a screen cannot be built or never settles, not when it looks different. Layout rules that must hold go in an ordinary test, such as `AuthBannerLayoutTests`.

The fixtures are chosen with `ALTUNE_UI_FIXTURE=signed-in` or `signed-out` (a Debug-only wiring in `App/AppComposition.swift`). The same variables, with `ALTUNE_UI_OPEN_URL` handing the app a link at launch, are what the smoke tests launch with; the app applies `ALTUNE_UI_APPEARANCE` with `preferredColorScheme`, because the simulator ignores the `-AppleInterfaceStyle` launch argument.

The minimum iOS version is 17: the app uses `@Observable` and the Observation framework instead of `ObservableObject`, and `onChange` with two parameters. Bundle id `com.altune.app.native` keeps it apart from the Expo app (`com.altune.app`). It builds for the simulator only, with no signing.

The app reads the server address from `ALTUNE_API_URL` when set (an Xcode scheme environment variable), else `https://api.altune.app`, the address the Expo release profiles use.

## Plan

1. This PR: the package, the generated client, native-body auth with its tests, the sign-in screen, a signed-in shell with an empty home, and the Linux and Mac checks.
2. Feature by feature to parity with the Expo app, one PR each, in the order of the backend modules: `library`, `search`, `download`, then `playback` (AVFoundation behind a port, implemented in the app target). Each feature ports the Expo rules and tests before its screens.
3. When the native app reaches parity: a release replaces the Expo build.
