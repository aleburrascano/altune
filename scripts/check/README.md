Repo checks: `precheck.sh` and every check it, the pre-push hook and CI run, each with its test in `__tests__/`.

- `precheck.sh --lint` runs at commit, `--fast` at push, `--full` in CI (`ci-precheck.sh`).
- `script-layout.sh` holds the script rules at zero: a README per script folder, nothing loose at `scripts/`, a test and a caller per script.
- `check-file.sh` runs the fast checks on one edited file; the editor hook calls it as `bash scripts/check/check-file.sh <path>`.
