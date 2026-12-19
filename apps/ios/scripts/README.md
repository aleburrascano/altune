The scripts and pins of the iOS app, run by apps/ios/checks and the ios-simulator CI job; each one finds the repo root from its own place and fails loudly.

- `app.pin`: the app folder (`swift_app_dir`) and the OpenAPI spec path (`openapi_spec`), the one place scripts read them from.
- `swiftlint.pin`: the pinned SwiftLint version and its sha256 per architecture.
- `checks.sh build|format|lint|api`: runs one Swift check; exit 3 when a tool is not installed.
- `raw-button.sh [repo-root]`: fails on a SwiftUI `Button` or an `onTapGesture` in any tracked Swift file but the `ActionButton` wrapper, at zero violations.
- `search-ordered-reads.sh [repo-root]`: fails on a server read in `AltuneSearch/Shell` outside a `Loader` fetch closure, a `ReadQueue` run block or a ticketed function, or the private functions only called from there, through any name that holds the server; or on a file with two `ReadQueue`s or a run on a queue it does not declare; or on a `ReadAsked` built anywhere in `AltuneKit/Sources` outside `Shell/ReadQueue.swift`; or on a server write (`add`, `remove`, `addTrack`, `retryDownload`) inside a `Task` block, or a ticket's stamp taken after a server read in the same function.
- `search-cancelled-reads.sh [repo-root]`: fails when a file in `AltuneSearch/Shell` names `.cancelled` or `.failed` on any type, reads `.isCancelled` on anything but `Task`, catches one failure case, or sets state inside `if Task.isCancelled` instead of calling the Core rule.
- `search-shell-rules.sh [repo-root]`: fails on a `switch`, a ternary, an `else if`, `&&` or `||`, a comma-joined condition, a deciding `case` pattern, `isEmpty` or `count` in a condition, a `??` fallback that is not a literal, arithmetic, a `where` clause, a collection search or a closure over a collection, a property set inside an `if let`, two early exits in a row, a Bool returned by an early exit, `min` or `max`, set algebra, `isEmpty`, a value comparison or a non-empty string literal in `AltuneSearch/Shell`.
- `search-busy-buttons.sh [repo-root]`: fails on a button in `Altune/Screens/Search` or `Altune/Screens/Components` that starts work, itself or through the function it names, with no `.disabled(` other than `.disabled(false)` in its modifier chain, or on an `onRetry:` that starts work without a call that shows loading.
- `openapi-generate.sh [--check]`: generates the Swift API client from the spec, or with `--check` fails when the committed files differ.
- `swiftlint-install.sh`: installs the pinned SwiftLint into the shared cache after its sha256 matches.
- `xcodebuild.sh [--shard K/N]`: builds the Altune scheme and runs its tests on a simulator, on a Mac.
- `__tests__/`: the self-tests of the scripts above, run by the `apps/ios/checks/script-tests.sh` check.
