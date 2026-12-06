#!/usr/bin/env bash
export name="web boundaries, dead code and duplication (whole tree)"
export tiers="push ci"
export inputs="apps/web"
export needs="npm"
export deps="apps/web"
. "$(dirname "$0")/../lib.sh"
cd apps/web
heavy npm run --silent fallow:dead-code
heavy npm run --silent fallow:rules
