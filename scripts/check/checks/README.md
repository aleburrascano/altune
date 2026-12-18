One file per whole-repo check that `scripts/check/run.sh` runs. The runner lists this folder and every `apps/*/checks/` and `packages/*/checks/` (through `scripts/check/check-files.sh`), so a new file is a new check; a check that serves one app or package lives in that project's `checks/` folder instead, and the `locality` check fails when it does not. Every file in a `checks/` folder ends in `.sh`.

A check file starts with `export` lines the runner reads, then sources `scripts/check/lib.sh` (a root check as `. "$(dirname "$0")/../lib.sh"`, a project check as `. "${CHECK_ROOT:?}/scripts/check/lib.sh"`) and runs the check. The runner exports `CHECK_ROOT`, `CHECK_TIER`, `CHECK_BASE`, `CHECK_BASE_REF` and `CHECK_PROJECT`, the project folder of a project check (`apps/api`), empty for a root check; `go_pin` in `lib.sh` reads the Go version from `$CHECK_PROJECT/go.mod`, or from the folder it is given. It exits 0 when the check passes, 3 when it could not run, anything else when it fails.

- `name`: what the check proves, shown in the output.
- `tiers`: any of `commit`, `push`, `ci`, space separated.
- `inputs`: the paths whose git tree hashes decide whether the check reran; `.` is the whole tree, `@head` the commit, `@daily` the date, `@shell` every tracked shell script. Empty means never cached.
- `base_key`: `1` when the result depends on the base commit.
- `narrowed`: `1` when the check runs only what the change affects. The runner exports `CHECK_AFFECTED_SINCE`, the base commit to select from, or `all` on main and when the check itself, a file it names or a script the checks share changed, with the reason in `CHECK_AFFECTED_WHY`. The check passes it to a selector (`affected_go_packages` in `lib.sh`, `vitest-affected.sh`, `affected-tests.sh`). A partial pass is cached for that base only; a whole pass of the same inputs serves any branch.
- `whole`: why a slow check whose inputs are a whole app cannot select. `affected-only.mjs` asks for `narrowed` or `whole`.
- `needs`: tools that must be installed, else the check is skipped.
- `deps`: node folders whose `node_modules` must be linked.
- `locks`: shared resources (`docker`) that only one check may hold at a time.
- `alone`: any value runs the check with nothing else running.

A `commit` check never takes a `heavy.sh` slot and never runs `npx`, `go run`, `go test`, `go vet` or a whole-tree tool (`__tests__/commit-tier.test.sh` fails it); it starts a prebuilt binary (`scripts/check/go-tool.sh`) or a `node_modules/.bin` tool on the staged files only.

A check that passed with unchanged inputs is served from `~/.cache/altune-check/`; `--no-cache` or `CHECK_NO_CACHE=1` reruns it. Failures are never cached.
