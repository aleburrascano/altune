#!/usr/bin/env bash
set -euo pipefail
usage="usage: jest-test-names-merge.sh DIR OUT   merges every jest-test-names.txt under DIR (one per jest shard) into OUT, sorted, so the list reads as one whole-suite run; fails when DIR holds none or they are all empty"
[ $# = 2 ] || { echo "$usage" >&2; exit 2; }
dir=$1
out=$2
[ -d "$dir" ] || { echo "::error::jest-test-names-merge: $dir is not a directory" >&2; exit 2; }
mapfile -t parts < <(find "$dir" -name 'jest-test-names.txt' -size +0c | sort)
[ "${#parts[@]}" -gt 0 ] || { echo "::error::jest-test-names-merge: no non-empty jest-test-names.txt under $dir, so a merged list would hide that nothing ran" >&2; exit 1; }
LC_ALL=C sort -u "${parts[@]}" >"$out"
echo "jest-test-names-merge: ${#parts[@]} shard lists, $(wc -l <"$out") tests in $out"
