The go-api checks that `scripts/check/run.sh` runs; one file per check, following the check-file contract in `scripts/check/checks/README.md`.

A check's id is its project folder and file name without `.sh`. It sources `scripts/check/lib.sh` through `CHECK_ROOT`, calls `go_pin` for the module's Go version, and runs the scripts in `apps/api/scripts/`. A test of a check lives in `__tests__/`.
