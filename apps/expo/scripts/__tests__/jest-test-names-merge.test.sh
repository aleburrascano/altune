#!/usr/bin/env bash
set -uo pipefail

script=$(cd "$(dirname "$0")/.." && pwd)/jest-test-names-merge.sh
fail=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

t() {
  local want=$1 name=$2 contains=$3; shift 3
  local out rc=0
  out=$(bash "$script" "$@" 2>&1) || rc=$?
  if [ "$rc" != "$want" ] || ! grep -qF -- "$contains" <<<"$out"; then
    echo "FAIL $name: exit $rc (want $want), output: $out"
    fail=1
  fi
}

mkdir -p "$work/in/jest-test-names-1" "$work/in/jest-test-names-2" "$work/in/jest-test-names-3"
printf 'src/b.test.ts :: b\nsrc/a.test.ts :: a\n' >"$work/in/jest-test-names-1/jest-test-names.txt"
printf 'src/c.test.ts :: c\n' >"$work/in/jest-test-names-2/jest-test-names.txt"
: >"$work/in/jest-test-names-3/jest-test-names.txt"

t 0 "shard lists merge" "2 shard lists, 3 tests" "$work/in" "$work/out.txt"
[ "$(cat "$work/out.txt")" = "$(printf 'src/a.test.ts :: a\nsrc/b.test.ts :: b\nsrc/c.test.ts :: c')" ] || { echo "FAIL merged list is sorted and whole: $(cat "$work/out.txt")"; fail=1; }

mkdir -p "$work/none"
t 1 "no list at all is a failure" "nothing ran" "$work/none" "$work/none.txt"
t 2 "a missing directory is a usage error" "is not a directory" "$work/absent" "$work/x.txt"
t 2 "no argument prints usage" "usage:"

exit "$fail"
