#!/usr/bin/env bash
export name="web accessibility of the screens a change affects (axe-core, WCAG 2.2 AA, every screen on main)"
export tiers="ci"
export inputs="apps/web apps/api/openapi.json spec/cases packages/design-tokens/tokens packages/design-tokens/fonts scripts/check/vitest-affected.sh"
export narrowed="1"
export needs="npx"
export deps="apps/web"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash scripts/check/vitest-affected.sh apps/web -t a11y
