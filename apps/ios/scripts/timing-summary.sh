#!/usr/bin/env bash
set -euo pipefail

usage="usage: timing-summary.sh build|test LOG   print where an xcodebuild log spent its time, so a slow iOS check names its slow part: 'build' prints the Build Timing Summary xcodebuild writes when it is run with -showBuildTimingSummary; 'test' prints the 15 slowest tests and the slowest suites from the Swift Testing and XCTest result lines (a line such as '✔ Test name() passed after 1.234 seconds' or 'Test Case ... passed (1.234 seconds)'); exits 2 on a bad call and 1 when the log has no timing lines, so a changed log format is noticed instead of printing nothing"

[ $# -eq 2 ] && [ -f "$2" ] || { echo "$usage" >&2; exit 2; }
mode=$1 log=$2

case $mode in
  build)
    summary=$(awk '/^Build Timing Summary/ { on = 1 } on { print } on && /^\*\* BUILD/ { exit }' "$log" | head -n 60)
    [ -n "$summary" ] || { echo "timing-summary: $log has no Build Timing Summary" >&2; exit 1; }
    printf '%s\n' "$summary"
    ;;
  test)
    awk '
      function secs(line,   m) {
        if (match(line, /after [0-9.]+ seconds/)) { m = substr(line, RSTART + 6, RLENGTH - 14); return m }
        if (match(line, /\([0-9.]+ seconds\)/)) { m = substr(line, RSTART + 1, RLENGTH - 10); return m }
        return ""
      }
      /(Test|Suite) .* (passed|failed)/ && secs($0) != "" {
        kind = ($0 ~ /Suite /) ? "suite" : "test"
        name = $0
        sub(/^[^A-Za-z]*(Test Case |Test |Suite )/, "", name)
        sub(/ (passed|failed).*$/, "", name)
        printf "%s\t%s\t%s\n", kind, secs($0), name
      }
    ' "$log" >"${TMPDIR:-/tmp}/timing-summary.$$"
    trap 'rm -f "${TMPDIR:-/tmp}/timing-summary.$$"' EXIT
    rows=${TMPDIR:-/tmp}/timing-summary.$$
    [ -s "$rows" ] || { echo "timing-summary: $log has no test timing lines" >&2; exit 1; }
    echo "timing-summary: slowest suites (seconds)"
    awk -F'\t' '$1 == "suite"' "$rows" | sort -t$'\t' -k2,2 -rn | head -n 15 | awk -F'\t' '{ printf "  %8s  %s\n", $2, $3 }'
    echo "timing-summary: slowest tests (seconds)"
    awk -F'\t' '$1 == "test"' "$rows" | sort -t$'\t' -k2,2 -rn | head -n 15 | awk -F'\t' '{ printf "  %8s  %s\n", $2, $3 }'
    awk -F'\t' '$1 == "test" { n++; s += $2 } END { printf "timing-summary: %d tests, %.1fs summed\n", n, s }' "$rows"
    ;;
  *) echo "$usage" >&2; exit 2 ;;
esac
