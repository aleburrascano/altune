#!/usr/bin/env bash
export name="go-api migration safety (squawk)"
export tiers="push ci"
export inputs="apps/api/migrations apps/api/.squawk.toml scripts/check/migration-truncate.sh"
export needs="squawk"
. "$(dirname "$0")/../lib.sh"
mapfile -t files < <(
  for f in apps/api/migrations/*.sql; do
    [ -f "$f" ] || continue
    base=$(basename "$f")
    [[ "$base" =~ ^0*(2[6-9]|[3-9][0-9]|[1-9][0-9]{2,})_ ]] || continue
    [[ "$base" == *_contract_* ]] && continue
    printf '%s\n' "$f"
  done
)
[ "${#files[@]}" -gt 0 ] || exit 0
squawk -c apps/api/.squawk.toml "${files[@]}"
bash scripts/check/migration-truncate.sh "${files[@]}"
