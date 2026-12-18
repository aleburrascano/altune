#!/usr/bin/env bash
export name="web lint (whole tree)"
export tiers="ci"
export inputs="apps/web"
export whole="its rules read types across files, so a change can break a file it does not touch, and eslint cannot name those files"
export needs="npx"
export deps="apps/web"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/web
heavy npx eslint --concurrency auto . --max-warnings 0
