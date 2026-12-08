#!/usr/bin/env bash
export name="web format (biome)"
export tiers="push ci"
export inputs="apps/web biome.json"
export needs="biome"
. "$(dirname "$0")/../lib.sh"
biome format apps/web/src
