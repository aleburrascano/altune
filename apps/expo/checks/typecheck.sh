#!/usr/bin/env bash
export name="mobile typecheck"
export tiers="ci"
export inputs="apps/expo"
export needs="npx"
export deps="apps/expo"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cache_dir=${CHECK_CACHE_DIR:-${HOME:-/tmp}/.cache/altune-check}
mkdir -p "$cache_dir"
cd apps/expo
heavy npx tsc --noEmit --incremental --tsBuildInfoFile "$cache_dir/tsc-expo.tsbuildinfo"
