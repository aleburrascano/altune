#!/usr/bin/env bash
export name="mobile format (biome)"
export tiers="push ci"
export inputs="apps/ios/src biome.json"
export needs="biome"
. "$(dirname "$0")/../lib.sh"
biome format apps/ios/src
