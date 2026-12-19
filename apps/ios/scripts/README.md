The scripts and pins of the iOS app, run by apps/ios/checks and the ios-simulator CI job; each one finds the repo root from its own place and fails loudly.

- `app.pin`: the app folder (`swift_app_dir`) and the OpenAPI spec path (`openapi_spec`), the one place scripts read them from.
- `swiftlint.pin`: the pinned SwiftLint version and its sha256 per architecture.
- `checks.sh build|format|lint|api`: runs one Swift check; exit 3 when a tool is not installed.
- `raw-button.sh [repo-root]`: fails on a SwiftUI `Button` or an `onTapGesture` in any tracked Swift file but the `ActionButton` wrapper, at zero violations.
- `search-ordered-reads.sh [repo-root]`: fails on a server read in `AltuneSearch/Shell` outside a `Loader` fetch closure, a `ReadQueue` run block or a ticketed function, or the private functions only called from there.
- `search-cancelled-reads.sh [repo-root]`: fails when a file in `AltuneSearch/Shell` names `.cancelled`, builds `.failed(` or catches one failure case instead of calling the Core rule.
- `search-shell-rules.sh [repo-root]`: fails on a `switch`, a ternary, an `else if`, `&&` or `||`, a value comparison or a non-empty string literal in `AltuneSearch/Shell`.
- `search-busy-buttons.sh [repo-root]`: fails on a button in `Altune/Screens/Search` or `Altune/Screens/Components` that starts work with no `.disabled(` in its modifier chain.
- `openapi-generate.sh [--check]`: generates the Swift API client from the spec, or with `--check` fails when the committed files differ.
- `swiftlint-install.sh`: installs the pinned SwiftLint into the shared cache after its sha256 matches.
- `xcodebuild.sh [--shard K/N]`: builds the Altune scheme and runs its tests on a simulator, on a Mac.
- `__tests__/`: the self-tests of the scripts above, run by the `apps/ios/checks/script-tests.sh` check.
