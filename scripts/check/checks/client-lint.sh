#!/usr/bin/env bash
export name="mobile lint (whole tree)"
export tiers="push ci"
export inputs="client"
export needs="npx"
export deps="client"
. "$(dirname "$0")/../lib.sh"
cd client
heavy npm run --silent lint
