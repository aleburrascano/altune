#!/usr/bin/env bash
export name="mobile lint (whole tree)"
export tiers="push ci"
export inputs="apps/expo"
export needs="npx"
export deps="apps/expo"
. "$(dirname "$0")/../lib.sh"
cd apps/expo
heavy npx eslint --concurrency auto .
