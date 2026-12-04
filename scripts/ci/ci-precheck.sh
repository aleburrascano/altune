#!/usr/bin/env bash
set -euo pipefail
usage="usage: ci-precheck.sh   run in CI from the checkout: precheck at PR scope against origin/main, or on a push to main against the commit before the push (BEFORE, else HEAD~1), with the go-api packages the change touches and their importers linted and tested, the whole module linted on a push to main, and mutation and the client jest suite left to their own jobs (gate-parity.mjs checks that the mobile-tests job runs the whole suite). Passes recorded in PRECHECK_CACHE_DIR let a check whose inputs are unchanged skip"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }
root=$(git rev-parse --show-toplevel)
cd "$root"
base=origin/main
if [ "${GITHUB_REF:-}" = refs/heads/main ]; then
  before=${BEFORE:-}
  if [ -n "${before//0/}" ] && git rev-parse --verify --quiet "$before^{commit}" >/dev/null; then
    base=$before
  else
    base=$(git rev-parse --verify --quiet HEAD~1) || { echo "ci-precheck: there is no commit before this push to main, so nothing was checked" >&2; exit 2; }
  fi
fi
export CLIENT_MUTATE_RUNS_ELSEWHERE=1
export PRECHECK_JEST_IN_CI_JOB=1
PRECHECK_WHOLE_MODULE=''
if [ "${GITHUB_REF:-}" = refs/heads/main ]; then PRECHECK_WHOLE_MODULE=1; fi
export PRECHECK_WHOLE_MODULE
exec bash scripts/precheck.sh --full "$base"
