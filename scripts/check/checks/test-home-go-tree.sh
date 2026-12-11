#!/usr/bin/env bash
export name="go-api test files live with their unit (whole tree)"
export tiers="commit push ci"
export inputs="apps/api scripts/check/test-home-tree.sh scripts/check/test-home.mjs scripts/check/history-complete.sh"
export needs="node"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/test-home-tree.sh apps/api
