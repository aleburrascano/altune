#!/usr/bin/env bash
export name="mobile prettier (whole tree)"
export tiers="push ci"
export inputs="apps/ios"
export needs="npx"
export deps="apps/ios"
. "$(dirname "$0")/../lib.sh"
cache_dir=${CHECK_CACHE_DIR:-${HOME:-/tmp}/.cache/altune-check}
mkdir -p "$cache_dir"
cd apps/ios
npx prettier --check --cache --cache-location "$cache_dir/prettier-ios.cache" --cache-strategy content "src/**/*.ts" "src/**/*.tsx"
