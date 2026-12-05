#!/usr/bin/env bash
export name="staged files pass the fast per-file checks (check-file)"
export tiers="commit"
. "$(dirname "$0")/../lib.sh"
rc=0
while IFS= read -r file; do
  [ -f "$file" ] || continue
  file_rc=0
  bash scripts/check/check-file.sh "$file" || file_rc=$?
  if [ "$file_rc" = 1 ] || [ "$file_rc" = 2 ]; then
    rc=1
  elif [ "$file_rc" != 0 ] && [ "$rc" = 0 ]; then
    rc=$file_rc
  fi
done < <(git diff --cached --name-only --diff-filter=ACMR)
exit "$rc"
