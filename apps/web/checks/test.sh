#!/usr/bin/env bash
export name="web unit and component tests (vitest)"
export tiers="ci"
export inputs="apps/web apps/api/openapi.json spec/cases packages/design-tokens/fonts"
export needs="npx"
export deps="apps/web"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/web
heavy npm run --silent test
