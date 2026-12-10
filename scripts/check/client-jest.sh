#!/usr/bin/env bash
set -euo pipefail
usage="usage: client-jest.sh OUT_DIR   runs the whole client jest suite as CI does (only shard I of N of it when JEST_SHARD is I/N), then writes OUT_DIR/jest.json and OUT_DIR/jest-test-names.txt (one line per test); exits with jest's own code, or 1 when the names could not be written"
[ $# = 1 ] || { echo "$usage" >&2; exit 2; }
out=$1
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$out"
out=$(cd "$out" && pwd)
cd "$here/../../apps/expo"
rc=0
shard=()
if [ -n "${JEST_SHARD:-}" ]; then
  case $JEST_SHARD in
    [1-9]*/[1-9]*) shard=("--shard=$JEST_SHARD") ;;
    *) echo "client-jest: JEST_SHARD '$JEST_SHARD' is not I/N, for example 2/4" >&2; exit 2 ;;
  esac
fi
extra=()
[ -z "${JEST_MAX_WORKERS:-}" ] || extra+=("--maxWorkers=$JEST_MAX_WORKERS")
[ -z "${JEST_CACHE_DIR:-}" ] || extra+=("--cacheDirectory" "$JEST_CACHE_DIR")
npx jest --ci --testTimeout=30000 "${shard[@]}" "${extra[@]}" --json --outputFile="$out/jest.json" || rc=$?
if [ ! -s "$out/jest.json" ]; then
  echo "::error::client-jest: jest wrote no report (exit $rc), so there is no list of test names" >&2
  exit "$((rc == 0 ? 1 : rc))"
fi
names_rc=0
bash "$here/jest-test-names.sh" "$out/jest.json" "$out/jest-test-names.txt" || names_rc=$?
[ "$rc" = 0 ] || exit "$rc"
exit "$names_rc"
