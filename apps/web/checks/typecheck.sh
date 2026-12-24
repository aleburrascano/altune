#!/usr/bin/env bash
export name="web typecheck"
export tiers="ci"
export inputs="apps/web apps/api/openapi.json"
export whole="a changed type can break a file the change does not touch, and tsc checks the program as one"
export needs="npx"
export deps="apps/web"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cache_dir=${CHECK_CACHE_DIR:-${HOME:-/tmp}/.cache/altune-check}
mkdir -p "$cache_dir"
cd apps/web
heavy npx tsc --noEmit --incremental --tsBuildInfoFile "$cache_dir/tsc-web.tsbuildinfo"
