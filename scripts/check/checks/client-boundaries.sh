#!/usr/bin/env bash
export name="mobile boundaries and duplication (whole tree)"
export tiers="push ci"
export inputs="apps/ios"
export needs="npm"
export deps="apps/ios"
. "$(dirname "$0")/../lib.sh"
cd apps/ios
heavy npm run --silent fallow:rules
