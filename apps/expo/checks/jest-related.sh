#!/usr/bin/env bash
export name="mobile jest, tests related to the changed hand-written source (CI's mobile-tests job runs all of jest; a regenerated *.generated.ts relates to nearly every test, and its drift check is the commit tier's)"
export tiers="push"
export inputs="apps/expo"
export needs="npx"
export deps="apps/expo"
export base_key="1"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
mapfile -t src < <(changed_files apps/expo | grep -E '^apps/expo/src/.*\.(ts|tsx)$' | grep -v -E '\.generated\.ts$' | sed 's#^apps/expo/##')
[ ${#src[@]} -gt 0 ] || { echo "no client source changed since base"; exit 0; }
cache_dir=${CHECK_CACHE_DIR:-${HOME:-/tmp}/.cache/altune-check}
mkdir -p "$cache_dir"
cd apps/expo
heavy npx jest --ci --passWithNoTests --forceExit --watchman=false --testTimeout=30000 --cacheDirectory "$cache_dir/jest-expo" --findRelatedTests "${src[@]}"
