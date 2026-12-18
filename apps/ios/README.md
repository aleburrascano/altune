`apps/ios` is the native iOS app (SwiftUI): the Xcode project holds the screens, and the Swift package `AltuneKit` holds the logic.

## Commands

No test here needs a database.

- Swift on this Linux box lives in swiftly's folder: `export PATH=$HOME/.local/share/swiftly/bin:$PATH` before any `swift` command.
- Test one module, from `apps/ios/AltuneKit`: `bash ~/.claude/bin/heavy.sh swift test --filter AltuneSearchTests`. Expect 3 to 5 minutes, nearly all of it the build. One suite: `--filter AltuneSearchTests.KindTitleTests`.
- Debug a test, after such a run has built it here: `lldb -- .build/debug/AltuneSearchTests-test-runner --testing-library swift-testing --filter AltuneSearchTests.KindTitleTests`, then `breakpoint set --file CoreTests.swift --line 292` and `run`.
- From the repo root: `bash apps/ios/scripts/checks.sh build` builds with warnings as errors and runs every package test. `format`, `lint` and `api` in place of `build` run the other Swift checks. `lint` needs the pinned SwiftLint: `bash apps/ios/scripts/swiftlint-install.sh`.
- After a change to `apps/api/openapi.json` or to the paths in `openapi-generator-config.yaml`: `bash apps/ios/scripts/openapi-generate.sh`, then commit the files it rewrites. A feature adds its paths to that filter when it first calls them.
- On a Mac only: `bash apps/ios/scripts/xcodebuild.sh` builds the app and runs its tests on a simulator. To run or debug the app, open `apps/ios/Altune.xcodeproj` in Xcode and run the `Altune` scheme. Nothing runs the app on Linux.
- A file in a module folder that is not Swift, such as `README.md` or `CLAUDE.md`, must be in that target's `exclude` list in `AltuneKit/Package.swift`.
- The build, format, lint and api checks run in CI only (`tiers="ci"` in `checks/`), and the simulator build and UI tests only in CI on macOS, so the hooks and `pnpm check` say nothing about them.

The app reads the server address from `ALTUNE_API_URL` when set (an Xcode scheme environment variable), else `https://api.altune.app`.

## The client rules

They apply to this app exactly as to the web app.

- Every `AltuneKit` module builds and tests on Linux, so nothing in it imports SwiftUI, Security or AVFoundation. Code that needs a device sits in the app target behind a port; the lock screen, interruptions and headphone buttons can only be proved on a device.
- Modules mirror the backend modules, as the web `features/` do (`apps/web/src/README.md`): a new feature takes the name of the backend module that owns its data, as a target in `AltuneKit` with `Core/`, `Ports/`, `Shell/` and `Adapters/` folders. It ports the web rules and tests before its screens.
- Screens never call the network. A view takes plain values and closures.
- The rules come from the server: what matches, what is owned, what comes first. The client shows what it gets. It words failures and never derives identity or ordering.
- A rule is a plain function in a package module, tested on Linux. A view only renders.
- Parse at the boundary: a draft returns a request or nothing, and the generated response types become the module's own types once, in the adapter.
- A fake has a contract test that the real adapter passes too, on the simulator when it needs a device framework.
- Tests use the clock, the server and the store through their ports and never wait on real time.
- The words a user reads come from `AltuneStrings` and the symbols from `AltuneIcons`, never from a literal in a view or core.
- The app supports iOS 17, so it uses `@Observable` instead of `ObservableObject`, and `onChange` with two parameters.
- No comments in code; a name or a test says it.

The bundle id `com.altune.app.native` and the auth link scheme `altune-native` differ from the earlier app's (`com.altune.app`, `altune`), so with both installed iOS never sends one app's link to the other. A release replaces the earlier app once this one reaches parity with the web app. The API must list `altune-native://**` in `AUTH_REDIRECT_ALLOW_LIST`, or sign-up, reset and Google links fall back to the site.

## The API client

- The generated client is committed, not built by a plugin: a cold `xcodebuild`, which is every CI run after a source change, never ran the plugin and failed with "Build input files cannot be found". The generator has its own manifest in `Tools/OpenAPIGenerator`, so the app's builds do not fetch or build it.
- `swift format` and SwiftLint skip the generated files, because generated code does not follow the app's style; the `api` check holds them.
- Build every client with `Client.forServer`; `ClientFallbackTests` fails on any other in `AltuneKit/Sources`. The server writes dates with 0 to 9 digits of a second, and the runtime's default format refuses a fraction on Apple platforms but accepts it on Linux, so the Linux tests miss such a fault. `AltuneTests/CapturedRepliesTests` decodes replies captured from the real server on the simulator.
- The generated enums are closed. An app already released fails to decode a reply that carries a value it does not know, and reports it as an unreadable reply, unless its client uses `EnumFallbackMiddleware` and `EnumRules.swift` lists the operation. `ClientFallbackTests` fails when a client is built without the middleware, and `SpecCoverageTests` fails when an enum field on a successful reply has no rule. Add a new value to the spec in a release that apps can read first.

## Lint and CI

- `trailing_comma` is off in SwiftLint because `swift format` writes trailing commas in multi-line collections, so the two cannot both pass; `swift format` owns commas.
- The pinned SwiftLint is the static Linux build without SourceKit, so the rules that need it, such as `unused_import`, do not run.
- The simulator job's build cache has no fallback key: an older cache once linked callers against an old `PlaybackFeature.init`. A full build on every changed push is the price.
- CI runs one simulator job and no `--shard`, because the repo's limit is 5 concurrent macOS jobs.

## Screen captures

A screen gets a capture, not a UI test. A UI test launches the app, which costs 10 to 55 seconds on a CI runner; a capture is drawn inside the hosted unit tests in about a second. `AltuneUITests/SmokeTests.swift` holds only the few flows that need real navigation. CI uploads the pictures as the `ios-screens` artifact, so the app's look can be seen without a Mac.

To capture a new screen, add a test method to a class in `AltuneTests/Captures/`, as the ones there do.

- The pictures are drawn with `drawHierarchy`, because SwiftUI's `ImageRenderer` cannot render `List`, `NavigationStack`, sheets or `MPVolumeView`.
- The services come from `CaptureFixtures.services`, which is the app's own composition on its Debug-only fakes, so a capture cannot show a state the app cannot reach. Put a new feature's fixture beside the existing ones and add a parameter there.
- `.appEnvironment(services)` is the one place that injects environment values. `AltuneApp` uses it too, so a capture and the app cannot drift. A screen that needs a new environment value gets it there.
- Drive the screen to its state through its model, not by tapping. When a screen keeps its state private, give its initializer a defaulted parameter for it, as `SignedInShell(initialTab:)` does.
- Render a sheet's content as the root, not through its presentation. Pass `ready` when the screen loads, so the picture is not taken while it still says "Loading". Pass `settling: .moving` for a screen that never stops animating.
- Never wait on a fixed time.
- The captures are for a person to review, not pixel-diff assertions: a test fails when a screen cannot be built or is never ready, not when it looks different. Layout rules that must hold go in an ordinary test, such as `AuthBannerLayoutTests`.
- The app applies `ALTUNE_UI_APPEARANCE` with `preferredColorScheme`, because the simulator ignores the `-AppleInterfaceStyle` launch argument.
