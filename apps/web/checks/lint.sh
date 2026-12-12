#!/usr/bin/env bash
export name="web lint (whole tree)"
export tiers="ci"
export inputs="apps/web"
export needs="npx"
export deps="apps/web"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/web
heavy npx eslint --concurrency auto . --max-warnings 0
