#!/usr/bin/env bash
export name="mobile prettier (whole tree)"
export tiers="push ci"
export inputs="client"
export needs="npx"
export deps="client"
. "$(dirname "$0")/../lib.sh"
cd client
npx prettier --check "src/**/*.ts" "src/**/*.tsx"
