#!/usr/bin/env bash
set -euo pipefail
usage="usage: ci-precheck.sh   run in CI from the checkout: the ci tier of scripts/check/run.sh against origin/main, or on a push to main against the commit before the push (BEFORE, else HEAD~1), limited to one shard when CHECK_SHARD is I/N; the go tests, jest, mutation and react-doctor run in their own jobs and are not repeated here"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }
root=$(git rev-parse --show-toplevel)
cd "$root"
export CLIENT_MUTATE_RUNS_ELSEWHERE=1
shard=()
[ -z "${CHECK_SHARD:-}" ] || shard=(--shard "$CHECK_SHARD")
exec bash scripts/check/run.sh ci "${shard[@]}"
