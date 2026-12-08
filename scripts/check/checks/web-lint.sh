#!/usr/bin/env bash
export name="web lint (whole tree)"
export tiers="push ci"
export inputs="apps/web"
export needs="npx"
export deps="apps/web"
. "$(dirname "$0")/../lib.sh"
cd apps/web
heavy npx eslint --concurrency auto . --max-warnings 0
