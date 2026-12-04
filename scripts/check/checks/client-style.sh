#!/usr/bin/env bash
export name="mobile mechanical style (changed lines)"
export tiers="push ci"
export inputs="client"
export needs="npx"
export deps="client"
export base_key="1"
. "$(dirname "$0")/../lib.sh"
cd client
node scripts/lint-changed-lines.mjs "$CHECK_BASE"
