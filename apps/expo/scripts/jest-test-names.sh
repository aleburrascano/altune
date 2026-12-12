#!/usr/bin/env bash
set -euo pipefail
usage="usage: jest-test-names.sh JEST_JSON OUT   writes one line per test from a jest --json report, 'client-relative file :: full test name', sorted, so two runs diff by name"
[ $# = 2 ] || { echo "$usage" >&2; exit 2; }
report=$1
out=$2
[ -s "$report" ] || { echo "::error::jest-test-names: $report is missing or empty, so there are no test names to list" >&2; exit 2; }
names=$(jq -r '[.testResults[] | .name as $file | .assertionResults[] | "\($file | sub("^.*/apps/expo/"; "")) :: \(.fullName)"] | sort | .[]' "$report") ||
  { echo "::error::jest-test-names: $report is not a jest --json report" >&2; exit 2; }
[ -n "$names" ] || { echo "::error::jest-test-names: $report lists no tests, so a list written from it would hide that nothing ran" >&2; exit 1; }
printf '%s\n' "$names" >"$out"
echo "jest-test-names: $(wc -l <"$out") tests listed in $out"
