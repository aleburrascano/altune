#!/usr/bin/env bash
export name="mobile jest, tests related to the changed source (CI's mobile-tests job runs all of jest)"
export tiers="push"
export inputs="client"
export needs="npx"
export deps="client"
export base_key="1"
. "$(dirname "$0")/../lib.sh"
mapfile -t src < <(changed_files client | grep -E '^client/src/.*\.(ts|tsx)$' | sed 's#^client/##')
[ ${#src[@]} -gt 0 ] || { echo "no client source changed since base"; exit 0; }
cd client
heavy npx jest --ci --passWithNoTests --forceExit --watchman=false --testTimeout=30000 --findRelatedTests "${src[@]}"
