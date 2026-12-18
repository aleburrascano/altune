#!/usr/bin/env bash
export name="web unit and component tests a change affects (vitest, every test on main)"
export tiers="ci"
export inputs="apps/web apps/api/openapi.json spec/cases spec/events packages/design-tokens/fonts scripts/check/vitest-affected.sh"
export narrowed="1"
export needs="npx"
export deps="apps/web"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash scripts/check/vitest-affected.sh apps/web -t "^(?!.*a11y)"
