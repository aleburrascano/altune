#!/usr/bin/env bash
export name="mobile boundaries and duplication (whole tree)"
export tiers="ci"
export inputs="apps/expo"
export needs="npm"
export deps="apps/expo"
. "$(dirname "$0")/../lib.sh"
cd apps/expo
heavy npm run --silent fallow:rules
