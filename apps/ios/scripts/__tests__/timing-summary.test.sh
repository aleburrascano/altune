#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
script=$PWD/timing-summary.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

failed() { echo "FAIL $1"; fail=1; }

cat >"$work/test.log" <<'LOG'
◇ Test run started.
✔ Test slowCapture() passed after 41.500 seconds.
✔ Test fastUnit() passed after 0.002 seconds.
✔ Suite CaptureSuite passed after 42.000 seconds.
Test Case '-[AltuneUITests.SmokeTests testOpens]' passed (12.250 seconds).
✘ Test broken() failed after 3.000 seconds with 1 issue.
Test case 'CloneSuite/testClone()' passed on 'Clone 1 of iPhone' (2.500 seconds)
✔ Test run with 120 tests in 15 suites passed after 520.000 seconds.
LOG
cat >"$work/build.log" <<'LOG'
CompileSwiftSources normal arm64
Build Timing Summary

CompileSwiftSources (1 task) | 90.100 seconds
Ld (1 task) | 4.200 seconds

** BUILD SUCCEEDED **
LOG
: >"$work/empty.log"

out=$(bash "$script" test "$work/test.log" 2>&1); rc=$?
[ "$rc" = 0 ] || failed "test mode exits 0, got $rc: $out"
first=$(printf '%s\n' "$out" | awk '/slowest tests/ { getline; print $1, $2; exit }')
[ "$first" = "41.500 slowCapture()" ] || failed "the slowest test is listed first: $first"
grep -q "CaptureSuite" <<<"$out" || failed "suites are listed: $out"
grep -q "5 tests, 59.3s summed" <<<"$out" || failed "xctest, clone and failed tests are counted and the run line is not: $out"
grep -q "CloneSuite/testClone()" <<<"$out" || failed "a Test case line is named without a case prefix: $out"

out=$(bash "$script" build "$work/build.log" 2>&1); rc=$?
[ "$rc" = 0 ] || failed "build mode exits 0, got $rc: $out"
grep -q "CompileSwiftSources (1 task)" <<<"$out" || failed "build mode prints the summary: $out"

bash "$script" test "$work/empty.log" >/dev/null 2>&1; [ $? = 1 ] || failed "a log with no timing lines exits 1"
bash "$script" build "$work/empty.log" >/dev/null 2>&1; [ $? = 1 ] || failed "a log with no build summary exits 1"
bash "$script" bogus "$work/test.log" >/dev/null 2>&1; [ $? = 2 ] || failed "an unknown mode exits 2"
bash "$script" test "$work/missing.log" >/dev/null 2>&1; [ $? = 2 ] || failed "a missing log exits 2"

[ "$fail" = 0 ] && echo "timing-summary.test.sh: all cases pass"
exit "$fail"
