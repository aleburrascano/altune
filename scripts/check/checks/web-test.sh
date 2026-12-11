#!/usr/bin/env bash
export name="web unit and component tests (vitest)"
export tiers="push ci"
export inputs="apps/web apps/api/openapi.json spec/cases packages/design-tokens/fonts"
export needs="npx"
export deps="apps/web"
. "$(dirname "$0")/../lib.sh"
cd apps/web
heavy npm run --silent test
