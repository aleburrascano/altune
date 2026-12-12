#!/usr/bin/env bash
export name="mobile format (biome)"
export tiers="push ci"
export inputs="apps/expo/src biome.json mise.toml scripts/check/mise-run.sh"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
pinned biome format apps/expo/src
