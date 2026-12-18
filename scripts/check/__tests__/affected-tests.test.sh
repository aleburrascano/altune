#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/affected-tests.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0
unset CHECK_AFFECTED_SINCE CHECK_AFFECTED_WHY

repo=$work/repo
g() { git -C "$repo" -c user.email=t@example.com -c user.name=t -c commit.gpgsign=false "$@"; }
write() {
  mkdir -p "$(dirname "$repo/$1")"
  printf '%s\n' "${2:-}" >"$repo/$1"
}

git init -qb main "$repo"
write api/deploy/host.sh 'echo host'
write api/deploy/release.sh '. ./host.sh'
write api/deploy/smoke.sh 'echo smoke'
write api/deploy/orphan.conf 'a'
write api/deploy/README.md 'smoke.sh and host.sh and release.sh'
write api/deploy/__tests__/release.test.sh 'bash ../release.sh'
write api/deploy/__tests__/smoke.test.sh 'bash ../smoke.sh'
write api/deploy/__tests__/static.test.sh 'echo static'
write api/migrations/001.sql ''
write web/a.ts ''
g add -A
g commit -qm base
tests=(api/deploy/__tests__/release.test.sh api/deploy/__tests__/smoke.test.sh api/deploy/__tests__/static.test.sh)

expect() {
  local desc=$1 want=$2 reason=$3 got
  got=$(cd "$repo" && CHECK_AFFECTED_SINCE=${since-main} bash "$script" api/deploy "${tests[@]}" 2>"$work/why" | xargs -rn1 basename | sed 's/\.test\.sh$//' | tr '\n' ' ')
  { [ "${got% }" = "$want" ] && grep -qF -- "$reason" "$work/why"; } ||
    { echo "FAIL $desc: want '$want' because '$reason', got '${got% }' ($(cat "$work/why"))"; failures=$((failures + 1)); }
}
on_branch() {
  g switch -qc "$1" main
  shift
  "$@"
  g add -A
  g commit -qm change
}

expect "no change selects no test" "" "selected: 0 of 3 tests of api/deploy"
since=all expect "everything is selected for 'all'" "release smoke static" "no base to compare with"
since=no-such-ref expect "a base that does not exist selects every test" "release smoke static" "git diff against no-such-ref failed"

on_branch direct write api/deploy/smoke.sh 'echo changed'
expect "a changed script selects the test that names it and no other" "smoke" "those that use a changed file: smoke.sh"
on_branch indirect write api/deploy/host.sh 'echo changed'
expect "a changed script selects the test of the script that uses it" "release" "host.sh"
on_branch test-only write api/deploy/__tests__/static.test.sh 'echo changed'
expect "a changed test selects itself" "static" "static.test.sh"
on_branch docs write api/deploy/README.md 'other words'
expect "markdown selects no test, though it names every script" "" "no file but markdown changed"
on_branch elsewhere write web/a.ts 'changed'
expect "a file outside the folder selects no test" "" "selected: 0 of 3"
on_branch orphan write api/deploy/orphan.conf 'b'
expect "a file no test leads to selects every test" "release smoke static" "orphan.conf changed, and no test names it"
on_branch migration write api/migrations/001.sql 'select 1;'
expect "a migration selects every test" "release smoke static" "api/migrations/001.sql changed"
remove_smoke() { rm "$repo/api/deploy/smoke.sh"; }
on_branch removed remove_smoke
expect "a removed script selects every test" "release smoke static" "api/deploy/smoke.sh was removed"

out=$(cd "$repo" && bash "$script" api/deploy 2>&1)
{ [ $? = 2 ] && grep -q "usage: affected-tests.sh" <<<"$out"; } || { echo "FAIL no tests prints the usage: $out"; failures=$((failures + 1)); }
out=$(cd "$repo" && bash "$script" api/gone a.test.sh 2>&1)
{ [ $? = 2 ] && grep -q "is not a folder" <<<"$out"; } || { echo "FAIL a missing folder is refused: $out"; failures=$((failures + 1)); }

[ "$failures" = 0 ] || { echo "affected-tests tests: $failures failed"; exit 1; }
echo "affected-tests tests ok"
