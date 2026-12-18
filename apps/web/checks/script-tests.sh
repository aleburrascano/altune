#!/usr/bin/env bash
export name="web lint rule and eslint config tests"
export tiers="ci"
export inputs="apps/web/eslint apps/web/eslint.config.js apps/web/eslint.config.test.js apps/web/src/shared/auth/index.ts apps/web/package.json"
export needs="node"
export deps="apps/web"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/web
heavy npm run --silent test:rules
