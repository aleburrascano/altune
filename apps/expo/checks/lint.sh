#!/usr/bin/env bash
export name="mobile lint (whole tree)"
export tiers="ci"
export inputs="apps/expo"
export needs="npx"
export deps="apps/expo"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/expo
heavy npx eslint --concurrency auto .
