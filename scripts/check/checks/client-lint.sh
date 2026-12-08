#!/usr/bin/env bash
export name="mobile lint (whole tree)"
export tiers="push ci"
export inputs="apps/ios"
export needs="npx"
export deps="apps/ios"
. "$(dirname "$0")/../lib.sh"
cd apps/ios
heavy npx eslint --concurrency auto .
