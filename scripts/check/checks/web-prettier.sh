#!/usr/bin/env bash
export name="web prettier (whole tree)"
export tiers="push ci"
export inputs="apps/web"
export needs="npx"
export deps="apps/web"
. "$(dirname "$0")/../lib.sh"
cd apps/web
npm run --silent format:check
