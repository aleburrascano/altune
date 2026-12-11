#!/usr/bin/env bash
export name="web accessibility (axe-core, WCAG 2.2 AA)"
export tiers="push ci"
export inputs="apps/web packages/design-tokens/tokens packages/design-tokens/fonts"
export needs="npx"
export deps="apps/web"
. "$(dirname "$0")/../lib.sh"
cd apps/web
heavy npm run --silent test:a11y
