#!/usr/bin/env bash
export name="every script passes biome lint and format, the app-code bar (scripts-biome)"
export tiers="push ci"
export inputs="scripts apps/api/scripts apps/dashboard/scripts apps/expo/scripts apps/ios/scripts apps/web/scripts biome.json mise.toml scripts/check/mise-run.sh"
. "$(dirname "$0")/../lib.sh"
dirs=(scripts)
for dir in apps/*/scripts packages/*/scripts; do
  [ -d "$dir" ] && dirs+=("$dir")
done
pinned biome check --error-on-warnings "${dirs[@]}"
