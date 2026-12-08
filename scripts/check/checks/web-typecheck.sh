#!/usr/bin/env bash
export name="web typecheck"
export tiers="push ci"
export inputs="apps/web apps/api/openapi.json"
export needs="npx"
export deps="apps/web"
. "$(dirname "$0")/../lib.sh"
cache_dir=${CHECK_CACHE_DIR:-${HOME:-/tmp}/.cache/altune-check}
mkdir -p "$cache_dir"
cd apps/web
heavy npx tsc --noEmit --incremental --tsBuildInfoFile "$cache_dir/tsc-web.tsbuildinfo"
