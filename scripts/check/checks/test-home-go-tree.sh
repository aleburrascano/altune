#!/usr/bin/env bash
export name="go-api test files live with their unit (whole tree)"
export tiers="ci"
export inputs="."
export needs="node"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/test-home-tree.sh services/go-api
