#!/usr/bin/env bash
set -euo pipefail
usage="usage: client-jest.sh OUT_DIR   runs the whole client jest suite as CI does, then writes OUT_DIR/jest.json and OUT_DIR/jest-test-names.txt (one line per test); exits with jest's own code, or 1 when the names could not be written"
[ $# = 1 ] || { echo "$usage" >&2; exit 2; }
out=$1
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$out"
out=$(cd "$out" && pwd)
cd "$here/../../client"
rc=0
npx jest --ci --testTimeout=30000 --json --outputFile="$out/jest.json" || rc=$?
if [ ! -s "$out/jest.json" ]; then
  echo "::error::client-jest: jest wrote no report (exit $rc), so there is no list of test names" >&2
  exit "$((rc == 0 ? 1 : rc))"
fi
names_rc=0
bash "$here/jest-test-names.sh" "$out/jest.json" "$out/jest-test-names.txt" || names_rc=$?
[ "$rc" = 0 ] || exit "$rc"
exit "$names_rc"
