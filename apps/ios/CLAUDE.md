@README.md

- Swift on this Linux box lives in swiftly's folder: `export PATH=$HOME/.local/share/swiftly/bin:$PATH` before any `swift` command.
- Test one module, from `apps/ios/AltuneKit`: `bash ~/.claude/bin/heavy.sh swift test --filter AltuneSearchTests`. Expect 3 to 5 minutes, nearly all of it the build.
- From the repo root: `bash apps/ios/scripts/checks.sh build` builds with warnings as errors and runs every package test. `format`, `lint` and `api` in place of `build` run the other Swift checks.
- A file in a module folder that is not Swift, such as `README.md` or `CLAUDE.md`, must be in that target's `exclude` list in `AltuneKit/Package.swift`.
- The build, format, lint and api checks run in CI only (`tiers="ci"` in `checks/`), and the simulator build and UI tests only in CI on macOS, so the hooks and `pnpm check` say nothing about them.
