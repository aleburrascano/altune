#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/jest-test-names.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

report=$work/jest.json
cat >"$report" <<'JSON'
{"testResults":[
 {"name":"/runner/work/altune/altune/apps/expo/src/b/__tests__/b.test.ts","assertionResults":[{"fullName":"b does two","status":"passed"},{"fullName":"b does one","status":"failed"}]},
 {"name":"/runner/work/altune/altune/apps/expo/src/a/__tests__/a.test.ts","assertionResults":[{"fullName":"a works","status":"passed"}]},
 {"name":"/runner/work/altune/altune/apps/expo/src/c/__tests__/empty.test.ts","assertionResults":[]}
]}
JSON

t() {
  local want=$1 name=$2 contains=$3; shift 3
  local out rc=0
  out=$(bash "$script" "$@" 2>&1) || rc=$?
  if [ "$rc" != "$want" ] || ! grep -qF -- "$contains" <<<"$out"; then
    echo "FAIL $name: exit $rc (want $want), output: $out"
    fail=1
  fi
}

t 0 "lists every test once" "3 tests listed" "$report" "$work/names.txt"
expected=$'src/a/__tests__/a.test.ts :: a works\nsrc/b/__tests__/b.test.ts :: b does one\nsrc/b/__tests__/b.test.ts :: b does two'
[ "$(cat "$work/names.txt")" = "$expected" ] || { echo "FAIL names are client-relative and sorted: $(cat "$work/names.txt")"; fail=1; }

printf '{"testResults":[]}' >"$work/none.json"
t 1 "a report with no tests fails loudly" "lists no tests" "$work/none.json" "$work/none.txt"
[ ! -e "$work/none.txt" ] || { echo "FAIL an empty report must not leave a names file"; fail=1; }

printf 'not json' >"$work/bad.json"
t 2 "a file that is not a jest report is refused" "is not a jest --json report" "$work/bad.json" "$work/bad.txt"
t 2 "a missing report is refused" "missing or empty" "$work/absent.json" "$work/absent.txt"
t 2 "wrong arguments print usage" "usage:" "$report"

exit $fail
