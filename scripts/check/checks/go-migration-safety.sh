#!/usr/bin/env bash
export name="go-api migration safety (squawk, every rule, on added migrations)"
export tiers="push ci"
export inputs="apps/api/migrations apps/api/.squawk.toml scripts/check/migration-truncate.sh mise.toml scripts/check/mise-run.sh"
export base_key="1"
. "$(dirname "$0")/../lib.sh"
mapfile -t files < <(git -c core.quotePath=false diff --name-only --diff-filter=A "$CHECK_BASE" -- 'apps/api/migrations/*.sql')
[ "${#files[@]}" -gt 0 ] || exit 0
pinned squawk -c apps/api/.squawk.toml "${files[@]}"
bash scripts/check/migration-truncate.sh "${files[@]}"
