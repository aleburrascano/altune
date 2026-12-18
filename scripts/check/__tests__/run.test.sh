#!/usr/bin/env bash
set -uo pipefail

HERE=$(cd "$(dirname "$0")/.." && pwd)
FAILURES=0
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

repo=$WORK/repo
cache=$WORK/cache
mkdir -p "$repo/scripts/check/checks" "$repo/src"
cp "$HERE/run.sh" "$HERE/lib.sh" "$HERE/budgets" "$HERE/check-files.sh" "$repo/scripts/check/"
git init -qb main "$repo"
g() { git -C "$repo" -c user.email=t@example.com -c user.name=t -c commit.gpgsign=false "$@"; }

fail() {
  printf 'FAIL: %s\n' "$1"
  FAILURES=$((FAILURES + 1))
}

stub() {
  local file=$1 name=$2 tiers=$3 inputs=$4 body=$5 extra=${6:-}
  {
    printf '#!/usr/bin/env bash\n'
    printf 'export name="%s"\n' "$name"
    printf 'export tiers="%s"\n' "$tiers"
    printf 'export inputs="%s"\n' "$inputs"
    [ -z "$extra" ] || printf '%s\n' "$extra"
    printf '%s\n' "$body"
  } >"$repo/scripts/check/checks/$file.sh"
}

commit() {
  g add -A
  g commit -qm "$1"
}

run() {
  local tier=$1 mode=()
  shift
  [ -z "${BUDGET_MODE:-}" ] || mode=(CHECK_BUDGET="$BUDGET_MODE")
  (cd "$repo" && env -u CHECK_BUDGET -u CHECK_NO_CACHE CHECK_CACHE_DIR="$cache" CHECK_JOBS="${CHECK_JOBS:-}" "${mode[@]}" bash scripts/check/run.sh "$tier" "$@" 2>&1)
}

printf 'one\n' >"$repo/src/a.txt"
printf 'one\n' >"$repo/other.txt"
stub alpha "alpha passes" "push ci" "src" "echo alpha ran >>\"\$CHECK_ROOT/calls.log\""
stub beta "beta passes" "push" "other.txt" "echo beta ran >>\"\$CHECK_ROOT/calls.log\""
stub gamma "gamma only in ci" "ci" "src" "echo gamma ran >>\"\$CHECK_ROOT/calls.log\""
printf 'calls.log\n' >"$repo/.gitignore"
commit one

rc=0
out=$(run push HEAD) || rc=$?
[ "$rc" = 0 ] || fail "a green push tier exits 0 (exit $rc): $out"
grep -qF "ok    alpha passes" <<<"$out" || fail "alpha must run in push: $out"
grep -qF "ok    beta passes" <<<"$out" || fail "beta must run in push: $out"
! grep -qF "gamma" <<<"$out" || fail "a ci-only check must not run in the push tier: $out"
grep -qF "run: push green, 2 checks" <<<"$out" || fail "the summary names the tier and the count: $out"

rc=0
out=$(run push HEAD) || rc=$?
grep -qF "ok    alpha passes (cached" <<<"$out" || fail "an unchanged input is served from the cache: $out"
grep -qF "ok    beta passes (cached" <<<"$out" || fail "an unchanged input is served from the cache for beta too: $out"
[ "$(grep -c 'alpha ran' "$repo/calls.log")" = 1 ] || fail "the cached check must not run again: $(cat "$repo/calls.log")"

rc=0
out=$(run push --no-cache HEAD) || rc=$?
! grep -qF "cached" <<<"$out" || fail "--no-cache ignores the cache: $out"
[ "$(grep -c 'alpha ran' "$repo/calls.log")" = 2 ] || fail "--no-cache reruns the check: $(cat "$repo/calls.log")"

printf 'two\n' >"$repo/src/a.txt"
commit two
out=$(run push HEAD) || true
grep -qF "ok    alpha passes (" <<<"$out" || fail "a changed input must rerun the check: $out"
! grep -qF "ok    alpha passes (cached" <<<"$out" || fail "a changed input must not be served from the cache: $out"
grep -qF "ok    beta passes (cached" <<<"$out" || fail "an untouched input must stay cached: $out"

printf 'three\n' >"$repo/src/a.txt"
out=$(run push HEAD) || true
! grep -qF "alpha passes (cached" <<<"$out" || fail "an input with uncommitted edits must never be served from the cache: $out"
g checkout -q -- src/a.txt

stub stagedinput "commit input" "commit" "src" "true"
commit stagedinput
out=$(run commit) || true
out=$(run commit) || true
grep -qF "ok    commit input (cached" <<<"$out" || fail "a clean tree serves a commit-tier check from the cache: $out"
printf 'staged\n' >"$repo/src/a.txt"
g add src/a.txt
out=$(run commit) || true
! grep -qF "commit input (cached" <<<"$out" || fail "a commit-tier input that is staged must never be served from the cache: $out"
grep -qF "ok    commit input (" <<<"$out" || fail "a staged commit-tier input reruns the check: $out"
g checkout -q HEAD -- src/a.txt
rm "$repo/scripts/check/checks/stagedinput.sh"
commit unstagedinput

stub headcheck "keyed on head" "ci" "@head" "true"
commit headcheck
out=$(run ci HEAD) || true
out=$(run ci HEAD) || true
grep -qF "ok    keyed on head (cached" <<<"$out" || fail "a clean tree serves a head-keyed check from the cache: $out"
printf 'dirty\n' >"$repo/other.txt"
out=$(run ci HEAD) || true
! grep -qF "keyed on head (cached" <<<"$out" || fail "a head-keyed check must not be served from the cache on a dirty tree: $out"
g checkout -q -- other.txt
rm "$repo/scripts/check/checks/headcheck.sh"
commit drop-headcheck

narrow_body="echo \"selected: since \$CHECK_AFFECTED_SINCE: \$CHECK_AFFECTED_WHY\""
stub narrow "narrow check" "ci" "src" "$narrow_body" 'export narrowed="1"'
commit narrow
narrow_base=$(g rev-parse HEAD)
g branch "narrow-base" "$narrow_base"
printf 'narrow\n' >"$repo/src/a.txt"
commit "change src"
narrow_line() { grep -A1 -F "narrow check" <<<"$out"; }

out=$(GITHUB_REF=refs/heads/pr/1 run ci narrow-base) || true
grep -qF "selected: since $narrow_base:" <<<"$(narrow_line)" || fail "a narrowed check selects since the merge base, and a green run shows what it selected: $out"
out=$(GITHUB_REF=refs/heads/pr/1 run ci narrow-base) || true
grep -qF "narrow check (cached" <<<"$out" || fail "the same change on the same base is served from the cache: $out"
out=$(GITHUB_REF=refs/heads/main run ci narrow-base) || true
grep -qF "selected: since all: main runs everything" <<<"$(narrow_line)" || fail "main never takes a pull request's partial pass, and runs everything: $out"
out=$(GITHUB_REF=refs/heads/pr/1 run ci HEAD) || true
grep -qF "narrow check (cached" <<<"$out" || fail "a pull request takes main's whole pass of the same inputs: $out"

printf 'narrow two\n' >"$repo/src/a.txt"
commit "change src again"
printf '\n' >>"$repo/scripts/check/lib.sh"
commit "change how checks run"
out=$(GITHUB_REF=refs/heads/pr/1 run ci narrow-base) || true
grep -qF "selected: since all: scripts/check/lib.sh changed, and it decides how checks run" <<<"$(narrow_line)" || fail "a change to what every check shares runs everything: $out"
shared_base=$(g rev-parse HEAD)
stub narrow "narrow check" "ci" "src" "$narrow_body; true" 'export narrowed="1"'
commit "change the check"
out=$(GITHUB_REF=refs/heads/pr/1 run ci "$shared_base") || true
grep -qF "selected: since all: scripts/check/checks/narrow.sh changed" <<<"$(narrow_line)" || fail "a change to the check itself runs everything it checks: $out"
mkdir -p "$repo/apps/one/checks" "$repo/apps/one/scripts"
printf 'true\n' >"$repo/apps/one/scripts/tool.sh"
printf 'true\n' >"$repo/apps/one/scripts/other.sh"
stub narrow "narrow check" "ci" "apps/one" "$narrow_body; bash apps/one/scripts/tool.sh" 'export narrowed="1"'
commit "the check runs a script"
script_base=$(g rev-parse HEAD)
printf 'echo other\n' >"$repo/apps/one/scripts/other.sh"
commit "change a script the check does not run"
out=$(GITHUB_REF=refs/heads/pr/1 run ci "$script_base") || true
grep -qF "selected: since $script_base:" <<<"$(narrow_line)" || fail "a script the check does not name leaves it narrowed: $out"
printf 'echo tool\n' >"$repo/apps/one/scripts/tool.sh"
commit "change the script the check runs"
out=$(GITHUB_REF=refs/heads/pr/1 run ci "$script_base") || true
grep -qF "selected: since all: apps/one/scripts/tool.sh changed, and this check runs it" <<<"$(narrow_line)" || fail "a change to a script the check runs, such as the one that pins its tool, runs everything: $out"
rm -r "$repo/scripts/check/checks/narrow.sh" "$repo/apps/one"
commit drop-narrow

stub alpha "alpha passes" "push ci" "src" 'echo alpha failing; echo second line; exit 1'
commit break
rc=0
out=$(run push HEAD) || rc=$?
[ "$rc" = 1 ] || fail "a failing check fails the run (exit $rc): $out"
grep -qF "FAIL  alpha passes" <<<"$out" || fail "the FAIL line names the check: $out"
grep -qF "alpha failing" <<<"$out" || fail "the failing check's output is shown: $out"
grep -qF "CHECK_ROOT=$repo bash scripts/check/checks/alpha.sh)" <<<"$out" || fail "the FAIL hint of a root check sets CHECK_ROOT and no CHECK_PROJECT: $out"
grep -qF "ok    beta passes" <<<"$out" || fail "the other checks still report: $out"
rc=0
out=$(run push HEAD) || rc=$?
[ "$rc" = 1 ] || fail "a failure is not cached, so it fails again (exit $rc): $out"
! grep -qF "alpha passes (cached" <<<"$out" || fail "a failure must never be recorded as a pass: $out"
grep -qE "^[0-9TZ:-]+	push	alpha passes$" "$cache/failures.tsv" || fail "a red check is appended to failures.tsv with its tier: $(cat "$cache/failures.tsv" 2>&1)"

stub alpha "alpha passes" "push ci" "src" 'exit 0'
stub delta "delta needs a tool" "push" "src" 'exit 0' 'export needs="no-such-tool-xyz"'
commit fix
rc=0
out=$(run push HEAD) || rc=$?
[ "$rc" = 3 ] || fail "a check that cannot run exits 3 (exit $rc): $out"
grep -qF "SKIP  delta needs a tool: no-such-tool-xyz not installed" <<<"$out" || fail "the SKIP line names the missing tool: $out"
rm "$repo/scripts/check/checks/delta.sh"

stub first "first is slow" "push" "" "i=0; while [ \$i -lt 300000 ]; do i=\$((i + 1)); done; echo first done"
stub second "second is quick" "push" "" 'echo second done'
commit order
out=$(CHECK_JOBS=2 run push HEAD) || true
first_line=$(grep -nF "first is slow" <<<"$out" | head -n 1 | cut -d: -f1)
second_line=$(grep -nF "second is quick" <<<"$out" | head -n 1 | cut -d: -f1)
{ [ -n "$first_line" ] && [ -n "$second_line" ] && [ "$first_line" -lt "$second_line" ]; } || fail "output stays in file order whatever finishes first: $out"
grep -qF "(cached" <<<"$(grep -F 'first is slow' <<<"$out")" && fail "a check with no inputs is never cached: $out"
rm "$repo/scripts/check/checks/first.sh" "$repo/scripts/check/checks/second.sh"

hold="mkdir \"\$CHECK_ROOT/busy\" || { echo OVERLAP; exit 1; }; i=0; while [ \$i -lt 200000 ]; do i=\$((i + 1)); done; rmdir \"\$CHECK_ROOT/busy\""
stub lock1 "lock one" "push" "" "$hold" 'export locks="db"'
stub lock2 "lock two" "push" "" "$hold" 'export locks="db"'
commit locks
rc=0
out=$(CHECK_JOBS=2 run push HEAD) || rc=$?
[ "$rc" = 0 ] || fail "checks sharing a lock must not overlap (exit $rc): $out"
rm "$repo/scripts/check/checks/lock1.sh" "$repo/scripts/check/checks/lock2.sh"

printf '#!/usr/bin/env bash\n' >"$repo/tool.sh"
printf '#!/bin/sh\n' >"$repo/noext"
stub shelly "shell scripts only" "push" "@shell" "echo shelly ran >>\"\$CHECK_ROOT/calls.log\""
commit shell
run push HEAD >/dev/null || true
printf 'four\n' >"$repo/src/a.txt"
commit unrelated
out=$(run push HEAD) || true
grep -qF "ok    shell scripts only (cached" <<<"$out" || fail "a change to a file that is no shell script must keep a shell check cached: $out"
printf '#!/bin/sh\necho changed\n' >"$repo/noext"
commit shebang
out=$(run push HEAD) || true
! grep -qF "ok    shell scripts only (cached" <<<"$out" || fail "a changed extensionless script with a shebang must rerun the shell check: $out"
printf 'echo edited\n' >>"$repo/tool.sh"
out=$(run push HEAD) || true
grep -qF "ok    shell scripts only (cached" <<<"$out" && fail "an uncommitted edit to a shell script must not be served from the cache: $out"
g checkout -q -- tool.sh
rm "$repo/scripts/check/checks/shelly.sh"

stub burner "burns two seconds" "push" "" "while [ \"\$SECONDS\" -lt 2 ]; do :; done"
printf 'commit 10\npush 1\nci 240\n' >"$repo/scripts/check/budgets"
rc=0
out=$(run push HEAD) || rc=$?
[ "$rc" = 0 ] || fail "over budget only warns when the budget is not enforced (exit $rc): $out"
grep -qF "OVER BUDGET: the push tier took" <<<"$out" || fail "an over-budget run says so: $out"
grep -qE "^  [0-9]+s  .*burns two seconds" <<<"$out" || fail "an over-budget run names its slowest checks: $out"
rc=0
out=$(BUDGET_MODE=enforce run push HEAD) || rc=$?
[ "$rc" = 1 ] || fail "an over-budget run fails when the budget is enforced (exit $rc): $out"
grep -qF "OVER BUDGET" <<<"$out" || fail "an enforced over-budget run says so: $out"
printf 'commit 10\nci 240\n' >"$repo/scripts/check/budgets"
rc=0
out=$(run push HEAD) || rc=$?
{ [ "$rc" = 3 ] && grep -qF "has no whole-seconds budget for the push tier" <<<"$out"; } || fail "a tier with no budget is an error, not an unchecked run (exit $rc): $out"
git -C "$repo" checkout -q -- scripts/check/budgets
rm "$repo/scripts/check/checks/burner.sh"

for name in s1 s2 s3 s4 s5; do
  stub "$name" "check $name" "ci" "" "echo $name ran"
done
printf 's1 50\ns2 40\ns3 30\ns4 20\ns5 10\ngamma 5\nlint 5\n' >"$repo/scripts/check/timings"
rm -f "$repo/scripts/check/checks/again.sh"
commit shards
all=$(run ci HEAD | grep -E '^ok ' | sed -E 's/^ok +//; s/ \(.*//' | sort)
joined=
for shard in 1/3 2/3 3/3; do
  rc=0
  out=$(run ci --shard "$shard" HEAD) || rc=$?
  [ "$rc" = 0 ] || fail "shard $shard must be green (exit $rc): $out"
  grep -qF "run: shard ${shard%/*} of 3" <<<"$out" || fail "a shard names itself: $out"
  joined+=$(grep -E '^ok ' <<<"$out" | sed -E 's/^ok +//; s/ \(.*//')$'\n'
done
[ "$(printf '%s' "$joined" | grep -v '^$' | sort)" = "$all" ] || fail "the shards together must run every check exactly once: shards ran [$(printf '%s' "$joined" | grep -v '^$' | sort | tr '\n' ',')] all is [$(tr '\n' ',' <<<"$all")]"
first=$(run ci --shard 1/3 HEAD)
grep -qF "ok    check s1 " <<<"$first" || fail "the heaviest check goes to the first shard: $first"
! grep -qF "ok    check s2 " <<<"$first" || fail "the second heaviest check goes to another shard: $first"
out=$(run ci --shard 4/3 HEAD) && rc=0 || rc=$?
[ "$rc" = 2 ] || fail "a shard number above the count exits 2 (exit $rc): $out"
out=$(run ci --shard x HEAD) && rc=0 || rc=$?
[ "$rc" = 2 ] || fail "a malformed shard exits 2 (exit $rc): $out"
rm -f "$repo"/scripts/check/checks/s?.sh "$repo/scripts/check/timings"

mkdir -p "$repo/apps/demo/checks"
{
  printf '#!/usr/bin/env bash\nexport name="demo project check"\nexport tiers="push"\nexport inputs="src"\n'
  printf '%s\n' ". \"\${CHECK_ROOT:?}/scripts/check/lib.sh\"" "echo \"project=\$CHECK_PROJECT\" >\"\$CHECK_ROOT/project.log\""
} >"$repo/apps/demo/checks/probe.sh"
printf 'project.log\n' >>"$repo/.gitignore"
commit project
out=$(run push HEAD) || fail "a project check runs in the push tier: $out"
grep -qF "ok    demo project check" <<<"$out" || fail "the runner discovers apps/*/checks: $out"
[ "$(cat "$repo/project.log")" = "project=apps/demo" ] || fail "a project check sees CHECK_PROJECT: $(cat "$repo/project.log")"
printf 'apps/demo/probe 77\n' >"$repo/scripts/check/timings"
out=$(run push --shard 1/2 HEAD) || fail "a shard run with a project timing key is green: $out"
rm -f "$repo/scripts/check/timings"
{
  printf '#!/usr/bin/env bash\nexport name="demo failing check"\nexport tiers="push"\nexport inputs="src"\n'
  printf '%s\n' ". \"\${CHECK_ROOT:?}/scripts/check/lib.sh\"" 'exit 1'
} >"$repo/apps/demo/checks/broken.sh"
commit broken-project
rc=0
out=$(run push HEAD) || rc=$?
grep -qF "CHECK_ROOT=$repo CHECK_PROJECT=apps/demo bash apps/demo/checks/broken.sh)" <<<"$out" || fail "the FAIL hint of a project check sets CHECK_ROOT and CHECK_PROJECT: $out"
rm -f "$repo/apps/demo/checks/broken.sh"
commit drop-broken-project
: >"$repo/apps/demo/checks/stray"
rc=0
out=$(run push HEAD) || rc=$?
[ "$rc" != 0 ] || fail "a file without .sh in a checks folder must fail the run: $out"
grep -qF "does not end in .sh" <<<"$out" || fail "the stray file is named: $out"
rm -rf "$repo/apps/demo"
commit "drop project"

stub swiftish "swift-like failure" "push" "src" 'printf "✘ Test foo() failed\n"; seq -f "Test bar() passed %g" 0 99; echo "error: last thing"; exit 1'
commit swiftish
rc=0
out=$(run push HEAD) || rc=$?
[ "$rc" = 1 ] || fail "a failing check fails the run (exit $rc): $out"
grep -qF "      ✘ Test foo() failed" <<<"$out" || fail "a failure line more than 60 lines above the end of the log is shown in the FAIL output: $out"
[ "$(grep -c "^      error: last thing" <<<"$out")" = 1 ] || fail "a failure line in the last 60 lines is shown once, not twice: $out"
rm "$repo/scripts/check/checks/swiftish.sh"
commit drop-swiftish

stub capped "capped failures" "push" "src" 'seq -f "failed case %03g" 0 49; seq -f "pass %g" 0 99; exit 1'
commit capped
rc=0
out=$(run push HEAD) || rc=$?
[ "$rc" = 1 ] || fail "a capped failure fails the run (exit $rc): $out"
[ "$(grep -cE "^      failed case [0-9]{3}$" <<<"$out")" = 40 ] || fail "at most 40 failure lines above the tail are shown: $out"
grep -qE "^      failed case 039$" <<<"$out" || fail "the first 40 failure lines are shown, in order: $out"
! grep -qE "^      failed case 040$" <<<"$out" || fail "the 41st failure line is not shown: $out"
rm "$repo/scripts/check/checks/capped.sh"
commit drop-capped

stub noisy "noisy passes" "push" "src" 'echo "✘ Test foo() failed"; echo "error: quiet"; exit 0'
commit noisy
rc=0
out=$(run push HEAD) || rc=$?
[ "$rc" = 0 ] || fail "a passing check with failure words in its log stays green (exit $rc): $out"
grep -qE "^ok    noisy passes \([0-9]+s\)$" <<<"$out" || fail "a passing check prints only its ok line: $out"
! grep -qF "✘" <<<"$out" || fail "a passing check's log is not printed: $out"
rm "$repo/scripts/check/checks/noisy.sh"
commit drop-noisy

rc=0
out=$(cd "$repo" && bash scripts/check/run.sh 2>&1) || rc=$?
{ [ "$rc" = 2 ] && grep -qF "usage:" <<<"$out"; } || fail "no tier prints the usage and exits 2 (exit $rc): $out"
rc=0
out=$(cd "$repo" && bash scripts/check/run.sh bogus 2>&1) || rc=$?
[ "$rc" = 2 ] || fail "an unknown tier exits 2 (exit $rc): $out"

rc=0
out=$(run ci HEAD) || rc=$?
grep -qF "gamma only in ci" <<<"$out" || fail "the ci tier runs the ci checks: $out"
! grep -qF "beta passes" <<<"$out" || fail "a push-only check must not run in the ci tier: $out"

[ "$FAILURES" = 0 ] && echo "run.test.sh: all cases pass"
exit "$FAILURES"
