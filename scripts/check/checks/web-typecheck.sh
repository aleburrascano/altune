#!/usr/bin/env bash
export name="web typecheck"
export tiers="push ci"
export inputs="apps/web apps/api/openapi.json"
export needs="npx"
export deps="apps/web"
. "$(dirname "$0")/../lib.sh"
cd apps/web
heavy npm run --silent typecheck
