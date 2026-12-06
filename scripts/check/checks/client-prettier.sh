#!/usr/bin/env bash
export name="mobile prettier (whole tree)"
export tiers="push ci"
export inputs="apps/ios"
export needs="npx"
export deps="apps/ios"
. "$(dirname "$0")/../lib.sh"
cd apps/ios
npx prettier --check "src/**/*.ts" "src/**/*.tsx"
