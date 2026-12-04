#!/usr/bin/env bash
export name="mobile boundaries and duplication (whole tree)"
export tiers="push ci"
export inputs="client"
export needs="npm"
export deps="client"
. "$(dirname "$0")/../lib.sh"
cd client
heavy npm run --silent fallow:rules
