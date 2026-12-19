The iOS checks run by scripts/check/run.sh, one file per check, each following the contract in scripts/check/checks/README.md.

- `api.sh`: the committed API client matches a fresh generation from apps/api/openapi.json.
- `build.sh`: AltuneKit builds with no warnings and its tests pass.
- `format.sh`: every Swift file of the app passes `swift format lint --strict`.
- `lint.sh`: every Swift file of the app passes SwiftLint `--strict`.
- `raw-button.sh`: no Swift file but the `ActionButton` wrapper builds a `Button` or calls `onTapGesture`; every control goes through `ActionButton`, `JourneyActionButton` or `onActionTap`.
- `search-ordered-reads.sh`: every server read in `AltuneSearch/Shell` runs in its one home, a `Loader` fetch closure, a `ReadQueue` turn or a function that issues a read ticket, whatever name holds the server, and each file reads through at most one `ReadQueue` that it declares, so every list lands in the order it was asked.
- `search-cancelled-reads.sh`: no file in `AltuneSearch/Shell` names `.cancelled` or `.failed` on any type, reads `.isCancelled` on anything but `Task`, or catches one failure case; what a failed or cancelled read leaves on screen is decided once in `AltuneSearch/Core`.
- `search-shell-rules.sh`: no file in `AltuneSearch/Shell` holds a pure rule: a `switch`, a ternary, an `else if`, `&&` or `||`, a condition that joins two checks with a comma, a `case` pattern that binds nothing or matches a nested value, `isEmpty` or `count` in a condition, `??` that falls back to anything but a literal or a bare case, arithmetic other than `+= 1` and `-= 1`, a `where` clause, `filter`, `sorted`, `reduce` or a `first`, `contains` or index search, a closure passed to `map`, `compactMap`, `flatMap` or `forEach`, a property set inside an `if let`, a guard that checks a condition straight after another, a comparison other than against `nil`, `true` or `false`, or a string literal other than `""`; Shell only wires parts and holds state. A line check cannot see a rule behind a Core-named property, or a start decision split across a guard and an `if` or across two functions; review catches those.
- `search-busy-buttons.sh`: every `ActionButton`, `JourneyActionButton` or `IconButton` in the search screens and shared components whose action starts work (`Task {`, `await` or `SaveTaps.`, itself or in the function it names) carries a `.disabled(` other than `.disabled(false)` in its modifier chain, and every `onRetry:` that starts work calls `load`, `reload`, `retry` or `retryLoad`, which show loading in place of the button.
- `script-tests.sh`: the self-tests of apps/ios/scripts and apps/ios/checks.

Each of the first four calls `apps/ios/scripts/checks.sh` with its own mode and names the script and pin files it runs in its `inputs`.
