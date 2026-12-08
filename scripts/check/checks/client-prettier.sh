#!/usr/bin/env bash
export name="mobile format (biome)"
export tiers="push ci"
export inputs="apps/ios/src biome.json mise.toml scripts/check/mise-run.sh"
. "$(dirname "$0")/../lib.sh"
pinned biome format apps/ios/src
