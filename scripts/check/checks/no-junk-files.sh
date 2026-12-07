#!/usr/bin/env bash
export name="no tracked file is empty without a reason, scratch, editor junk or build output (no-junk-files)"
export tiers="commit push ci"
export inputs="."
export needs="node"
. "$(dirname "$0")/../lib.sh"
node scripts/check/no-junk-files.mjs
