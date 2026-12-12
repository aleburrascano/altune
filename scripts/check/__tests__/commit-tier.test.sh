#!/usr/bin/env bash
set -uo pipefail

root=$(cd "$(dirname "$0")/../../.." && pwd)
mapfile -t files < <(bash "$root/scripts/check/check-files.sh" "$root" | cut -f2)
fail=0
count=0

for file in "${files[@]/#/$root/}"; do
  grep -qE '^export tiers="[^"]*\bcommit\b[^"]*"$' "$file" || continue
  count=$((count + 1))
  for banned in 'heavy ' 'npx ' 'go run' 'go test' 'go vet' '\.\./\.\.' 'ls-files'; do
    if grep -nE "^[^#]*$banned" "$file" | grep -vE '^[0-9]+:export ' >/dev/null; then
      echo "FAIL ${file##*/} is in the commit tier but uses '$banned': the commit tier takes no heavy slot, no npx, no go run and no whole-tree tool"
      fail=1
    fi
  done
done

[ "$count" -gt 0 ] || { echo "FAIL no check is in the commit tier"; fail=1; }
[ "$fail" = 0 ] && echo "commit-tier.test.sh: all $count commit checks stay light"
exit "$fail"
