#!/usr/bin/env bash
export name="mobile typecheck"
export tiers="push ci"
export inputs="apps/ios"
export needs="npx"
export deps="apps/ios"
. "$(dirname "$0")/../lib.sh"
cache_dir=${CHECK_CACHE_DIR:-${HOME:-/tmp}/.cache/altune-check}
mkdir -p "$cache_dir"
cd apps/ios
heavy npx tsc --noEmit --incremental --tsBuildInfoFile "$cache_dir/tsc-ios.tsbuildinfo"
