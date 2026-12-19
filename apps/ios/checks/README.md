The iOS checks run by scripts/check/run.sh, one file per check, each following the contract in scripts/check/checks/README.md.

- `api.sh`: the committed API client matches a fresh generation from apps/api/openapi.json.
- `build.sh`: AltuneKit builds with no warnings and its tests pass.
- `format.sh`: every Swift file of the app passes `swift format lint --strict`.
- `lint.sh`: every Swift file of the app passes SwiftLint `--strict`.
- `raw-button.sh`: no Swift file but the `ActionButton` wrapper builds a `Button` or calls `onTapGesture`; every control goes through `ActionButton`, `JourneyActionButton` or `onActionTap`.
- `search-ordered-reads.sh`: every server read in `AltuneSearch/Shell` runs in its one home, a `Loader` fetch closure, a `ReadQueue` turn or a function that issues a read ticket, so every list lands in the order it was asked.
- `search-cancelled-reads.sh`: no file in `AltuneSearch/Shell` names `.cancelled`, builds `.failed(` or catches one failure case; what a failed or cancelled read leaves on screen is decided once in `AltuneSearch/Core`.
- `search-shell-rules.sh`: no file in `AltuneSearch/Shell` holds a pure rule: a `switch`, a ternary, an `else if`, `&&` or `||`, a comparison other than against `nil`, `true` or `false`, or a string literal other than `""`; Shell only wires parts and holds state.
- `search-busy-buttons.sh`: every `ActionButton`, `JourneyActionButton` or `IconButton` in the search screens and shared components whose action starts work (`Task {`, `await` or `SaveTaps.`) carries a `.disabled(` in its modifier chain.
- `script-tests.sh`: the self-tests of apps/ios/scripts and apps/ios/checks.

Each of the first four calls `apps/ios/scripts/checks.sh` with its own mode and names the script and pin files it runs in its `inputs`.
