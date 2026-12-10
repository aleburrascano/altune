#!/usr/bin/env bash
export name="mobile jest, tests related to the changed source (CI's mobile-tests job runs all of jest)"
export tiers="push"
export inputs="apps/ios"
export needs="npx"
export deps="apps/ios"
export base_key="1"
. "$(dirname "$0")/../lib.sh"
mapfile -t src < <(changed_files apps/ios | grep -E '^apps/ios/src/.*\.(ts|tsx)$' | sed 's#^apps/ios/##')
[ ${#src[@]} -gt 0 ] || { echo "no client source changed since base"; exit 0; }
cache_dir=${CHECK_CACHE_DIR:-${HOME:-/tmp}/.cache/altune-check}
mkdir -p "$cache_dir"
cd apps/ios
heavy npx jest --ci --passWithNoTests --forceExit --watchman=false --testTimeout=30000 --cacheDirectory "$cache_dir/jest-ios" --findRelatedTests "${src[@]}"
