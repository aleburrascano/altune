#!/usr/bin/env bash
export name="test files live with their unit"
export tiers="commit push ci"
export inputs="."
export needs="node"
export base_key="1"
. "$(dirname "$0")/../lib.sh"
node scripts/check/test-home.mjs "$CHECK_BASE"
