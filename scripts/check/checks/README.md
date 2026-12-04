One file per check that `scripts/check/run.sh` runs; the runner lists this folder, so a new file is a new check.

A check file starts with `export` lines the runner reads, then sources `../lib.sh` and runs the check. It exits 0 when the check passes, 3 when it could not run, anything else when it fails.

- `name`: what the check proves, shown in the output.
- `tiers`: any of `commit`, `push`, `ci`, space separated.
- `inputs`: the paths whose git tree hashes decide whether the check reran; `.` is the whole tree, `@head` the commit, `@daily` the date, `@shell` every tracked shell script. Empty means never cached.
- `base_key`: `1` when the result depends on the base commit.
- `needs`: tools that must be installed, else the check is skipped.
- `deps`: node folders whose `node_modules` must be linked.
- `locks`: shared resources (`docker`) that only one check may hold at a time.
- `alone`: any value runs the check with nothing else running.

A `commit` check never takes a `heavy.sh` slot and never runs `npx`, `go run`, `go test`, `go vet` or a whole-tree tool (`__tests__/commit-tier.test.sh` fails it); it starts a prebuilt binary (`scripts/check/go-tool.sh`) or a `node_modules/.bin` tool on the staged files only.

A check that passed with unchanged inputs is served from `~/.cache/altune-check/`; `--no-cache` or `CHECK_NO_CACHE=1` reruns it. Failures are never cached.
