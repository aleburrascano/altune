#!/usr/bin/env bash
export name="go-api test files live with their unit (whole tree)"
export tiers="commit push ci"
export inputs="apps/api scripts/check/test-home.mjs scripts/check/history-complete.sh"
export needs="node"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash "$CHECK_ROOT/apps/api/scripts/test-home-tree.sh" apps/api
