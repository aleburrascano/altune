Repo checks: `run.sh` runs the checks in `checks/` for a tier, and every other script here is one check or a helper for one, each with its test in `__tests__/`.

- `bash scripts/check/run.sh commit` runs at commit (staged files, secrets, comments; under 10 seconds), `push` at push (under 3 minutes with warm caches), `ci` in the `precheck` job of `pr-checks` (`ci-precheck.sh`). CI is the gate; the hooks only catch what is cheap to catch early.
- Checks run in parallel up to one per CPU, their output buffered and printed whole in file order; the first failure fails the run, and a check that declares `locks` never overlaps another that holds the same lock (none does today: the docker self-tests use separate names and ports).
- A check whose inputs are unchanged since it last passed is served from `~/.cache/altune-check/` (`actions/cache` in CI); `--no-cache` or `CHECK_NO_CACHE=1` reruns everything. Only passes are cached.
- The heavy suites run sharded in `pr-checks`, each in one job group: `ci-precheck.sh` takes `CHECK_SHARD=I/N` (balanced by `timings`), `go-test-shard.sh I/N` takes the Go packages (balanced by `go-test-timings`, regenerate from a run's `ok` lines), and `client-jest.sh` takes `JEST_SHARD=I/N`, whose per-shard names `jest-test-names-merge.sh` joins back into the `jest-test-names` artifact. `pr-ci-dupes.mjs` fails when a suite runs in two job groups.
- To add a check, add a file to `checks/` (see `checks/README.md`); nothing else lists it.
- `script-layout.sh` holds the script rules at zero: a README per script folder, nothing loose at `scripts/`, a test and a caller per script.
- `check-file.sh` runs the fast checks on one edited file; the editor hook calls it as `bash scripts/check/check-file.sh <path>`.
