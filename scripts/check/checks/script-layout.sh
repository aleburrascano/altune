#!/usr/bin/env bash
export name="script folders have a README, none is loose, every script has a test and a caller (script-layout)"
export tiers="commit push ci"
export inputs="."
export needs="node"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/script-layout.sh
