#!/usr/bin/env bash
set -uo pipefail

check_dir=$(cd "$(dirname "$0")/.." && pwd)
ids=$(bash "$check_dir/check-files.sh" | cut -f1) || { echo "FAIL scripts/check/check-files.sh could not list the checks"; exit 1; }
fail=0
count=0

while read -r key seconds extra; do
  count=$((count + 1))
  grep -qxF -- "$key" <<<"$ids" || { echo "FAIL scripts/check/timings names $key, which is not a check id from scripts/check/check-files.sh"; fail=1; }
  case $seconds in '' | *[!0-9]*) echo "FAIL scripts/check/timings gives $key the weight '$seconds', which is not whole seconds"; fail=1 ;; esac
  [ -z "$extra" ] || { echo "FAIL scripts/check/timings line for $key has more than a name and a weight"; fail=1; }
done <"$check_dir/timings"

[ "$count" -gt 0 ] || { echo "FAIL scripts/check/timings is empty"; fail=1; }
[ "$fail" = 0 ] && echo "timings.test.sh: all $count weights name a check"
exit "$fail"
