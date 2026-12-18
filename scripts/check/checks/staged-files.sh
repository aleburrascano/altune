#!/usr/bin/env bash
export name="staged files pass the fast per-file checks (check-file)"
export tiers="commit"
. "$(dirname "$0")/../lib.sh"
list=$(mktemp)
trap 'rm -f "$list"' EXIT
while IFS= read -r file; do
  if [ -f "$file" ]; then printf '%s\n' "$file"; fi
done < <(git diff --cached --name-only --diff-filter=ACMR) >"$list"
[ -s "$list" ] || exit 0
rc=0
bash scripts/check/check-file.sh --tier commit --files-from "$list" || rc=$?
[ "$rc" != 2 ] || rc=1
exit "$rc"
