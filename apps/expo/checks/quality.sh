#!/usr/bin/env bash
export name="mobile fallow and react-doctor (CI's mobile-quality job runs these)"
export tiers="push"
export inputs="apps/expo"
export needs="npm"
export deps="apps/expo"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/expo
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
npm run --silent fallow >"$out/fallow.log" 2>&1 &
p_fallow=$!
heavy npm run --silent react-doctor >"$out/doctor.log" 2>&1 &
p_doctor=$!
rc=0
wait "$p_fallow" || rc=1
cat "$out/fallow.log"
wait "$p_doctor" || rc=1
cat "$out/doctor.log"
exit "$rc"
