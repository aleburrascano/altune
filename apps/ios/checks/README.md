The iOS checks run by scripts/check/run.sh, one file per check, each following the contract in scripts/check/checks/README.md.

- `api.sh`: the committed API client matches a fresh generation from apps/api/openapi.json.
- `build.sh`: AltuneKit builds with no warnings and its tests pass.
- `format.sh`: every Swift file of the app passes `swift format lint --strict`.
- `lint.sh`: every Swift file of the app passes SwiftLint `--strict`.
- `script-tests.sh`: the self-tests of apps/ios/scripts and apps/ios/checks.

Each of the first four calls `apps/ios/scripts/checks.sh` with its own mode and names the script and pin files it runs in its `inputs`.
