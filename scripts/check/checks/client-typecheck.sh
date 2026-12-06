#!/usr/bin/env bash
export name="mobile typecheck"
export tiers="push ci"
export inputs="apps/ios"
export needs="npx"
export deps="apps/ios"
. "$(dirname "$0")/../lib.sh"
cd apps/ios
heavy npx tsc --noEmit
