#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/vitest-affected.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0
unset CHECK_AFFECTED_SINCE CHECK_AFFECTED_WHY

repo=$work/repo
mkdir -p "$work/bin" "$work/home"
cat >"$work/bin/npx" <<'SH'
#!/usr/bin/env bash
printf '%s|%s\n' "${PWD##*/}" "$*" >"$STUB_LOG"
exit "${STUB_RC:-0}"
SH
chmod +x "$work/bin/npx"

g() { git -C "$repo" -c user.email=t@example.com -c user.name=t -c commit.gpgsign=false "$@"; }
write() {
  mkdir -p "$(dirname "$repo/$1")"
  printf '%s\n' "${2:-}" >"$repo/$1"
}
git init -qb main "$repo"
write apps/web/package.json '{}'
write apps/web/vite.config.ts ''
write apps/web/README.md ''
write apps/web/eslint/rule.js ''
write apps/web/src/a.ts 'export const a = 1;'
write apps/web/src/generated/wire.ts ''
write apps/web/src/disk.test.ts "import { readFileSync } from 'node:fs';"
write apps/web/testing/setup.ts ''
write apps/web/testing/fakes.ts ''
write spec/cases/one.json '{}'
write apps/api/openapi.json '{}'
write apps/ios/x.swift ''
g add -A
g commit -qm base

expect() {
  local desc=$1 want=$2 reason=$3 got
  rm -f "$work/ran"
  (cd "$repo" && PATH="$work/bin:$PATH" HOME="$work/home" STUB_LOG="$work/ran" CHECK_AFFECTED_SINCE=${since-main} bash "$script" apps/web -t 'not a11y' 2>"$work/why")
  got=$(cat "$work/ran" 2>/dev/null || true)
  { [ "$got" = "$want" ] && grep -qF -- "$reason" "$work/why"; } ||
    { echo "FAIL $desc: want '$want' because '$reason', got '$got' ($(cat "$work/why"))"; failures=$((failures + 1)); }
}
on_branch() {
  g switch -qc "$1" main
  shift
  "$@"
  g add -A
  g commit -qm change
}
every="web|vitest run -t not a11y"

expect "no change runs no test and says so" "" "selected: no test of apps/web"
since=all expect "everything runs for 'all'" "$every" "selected: every test of apps/web: no base to compare with"
since=no-such-ref expect "a base that does not exist runs everything" "$every" "git diff against no-such-ref failed"

on_branch source write apps/web/src/a.ts 'export const a = 2;'
expect "a changed source runs the tests that import it, and those that read from disk" \
  "web|vitest related --run src/a.ts src/disk.test.ts -t not a11y" "import one of 1 changed files: src/a.ts"
grep -qF "selected: and the tests that use a file reading from disk: src/disk.test.ts" "$work/why" || { echo "FAIL the disk readers are named: $(cat "$work/why")"; failures=$((failures + 1)); }
rc=0
(cd "$repo" && PATH="$work/bin:$PATH" HOME="$work/home" STUB_RC=1 STUB_LOG="$work/ran" CHECK_AFFECTED_SINCE=main bash "$script" apps/web 2>/dev/null) || rc=$?
[ "$rc" = 1 ] || { echo "FAIL a red vitest is red: exit $rc"; failures=$((failures + 1)); }

on_branch fake write apps/web/testing/fakes.ts 'export {};'
expect "a changed test helper runs the tests that import it" "web|vitest related --run testing/fakes.ts src/disk.test.ts -t not a11y" "testing/fakes.ts"
for path in apps/web/README.md apps/ios/x.swift; do
  on_branch "none-$(tr '/.' '--' <<<"$path")" write "$path" changed
  expect "$path reaches no test" "" "no file its tests can reach changed"
done
for path in apps/web/eslint/rule.js apps/web/review-checks.json apps/web/package.json apps/web/package-lock.json apps/web/vite.config.ts apps/web/testing/setup.ts apps/web/src/generated/wire.ts spec/cases/one.json apps/api/openapi.json; do
  on_branch "every-$(tr '/.' '--' <<<"$path")" write "$path" changed
  expect "$path runs everything" "$every" "$path changed"
done
remove_source() { rm "$repo/apps/web/src/a.ts"; }
on_branch removed remove_source
expect "a removed source runs everything" "$every" "apps/web/src/a.ts was removed"

out=$(cd "$repo" && bash "$script" 2>&1)
{ [ $? = 2 ] && grep -q "usage: vitest-affected.sh" <<<"$out"; } || { echo "FAIL no app prints the usage: $out"; failures=$((failures + 1)); }
out=$(cd "$repo" && bash "$script" apps/gone 2>&1)
{ [ $? = 2 ] && grep -q "has no package.json" <<<"$out"; } || { echo "FAIL a folder that is no app is refused: $out"; failures=$((failures + 1)); }

[ "$failures" = 0 ] || { echo "vitest-affected tests: $failures failed"; exit 1; }
echo "vitest-affected tests ok"
