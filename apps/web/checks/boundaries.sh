#!/usr/bin/env bash
export name="web boundaries, dead code and duplication (whole tree)"
export tiers="ci"
export inputs="apps/web"
export needs="npm"
export deps="apps/web"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/web
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
heavy npm run --silent fallow:dead-code >"$out/dead.log" 2>&1 &
p_dead=$!
heavy npm run --silent fallow:rules >"$out/rules.log" 2>&1 &
p_rules=$!
rc=0
wait "$p_dead" || rc=1
cat "$out/dead.log"
wait "$p_rules" || rc=1
cat "$out/rules.log"
exit "$rc"
