#!/usr/bin/env bash
export name="web prettier (whole tree)"
export tiers="push ci"
export inputs="apps/web"
export needs="npx"
export deps="apps/web"
. "$(dirname "$0")/../lib.sh"
cache_dir=${CHECK_CACHE_DIR:-${HOME:-/tmp}/.cache/altune-check}
mkdir -p "$cache_dir"
cd apps/web
npx prettier --check --cache --cache-location "$cache_dir/prettier-web.cache" --cache-strategy content .
