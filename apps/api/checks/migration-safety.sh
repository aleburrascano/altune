#!/usr/bin/env bash
export name="go-api migration safety (squawk, every rule, on added migrations)"
export tiers="commit push ci"
export inputs="apps/api/migrations apps/api/.squawk.toml apps/api/scripts/migration-banned.sh mise.toml scripts/check/mise-run.sh"
export base_key="1"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
added=$(git -c core.quotePath=false diff --name-only --diff-filter=A "$CHECK_BASE" -- 'apps/api/migrations/*.sql')
[ -n "$added" ] || exit 0
mapfile -t files <<<"$added"
wrapped=()
autocommit=()
for file in "${files[@]}"; do
  if grep -Eqi '^[[:space:]]*--[[:space:]]*migrate:no-transaction[[:space:]]*$' "$file" || sed -E 's/--.*//' "$file" | grep -qiw CONCURRENTLY; then
    autocommit+=("$file")
  else
    wrapped+=("$file")
  fi
done
status=0
if [ "${#wrapped[@]}" -gt 0 ]; then
  pinned squawk -c apps/api/.squawk.toml "${wrapped[@]}" || status=1
fi
if [ "${#autocommit[@]}" -gt 0 ]; then
  pinned squawk -c apps/api/.squawk.toml --no-assume-in-transaction "${autocommit[@]}" || status=1
fi
bash "$CHECK_ROOT/apps/api/scripts/migration-banned.sh" "${files[@]}" || status=1
exit "$status"
