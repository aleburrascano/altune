#!/usr/bin/env bash
export name="every script passes biome lint and format, the app-code bar (scripts-biome)"
export tiers="push ci"
export inputs="scripts apps/api/scripts apps/dashboard/scripts apps/expo/scripts apps/ios/scripts apps/web/scripts packages biome.json mise.toml scripts/check/mise-run.sh"
. "$(dirname "$0")/../lib.sh"
dirs=(scripts)
for dir in apps/*/scripts packages/*/scripts packages/*/src packages/*/__tests__; do
  [ -d "$dir" ] && dirs+=("$dir")
done
for file in packages/*/*.mjs; do
  [ -f "$file" ] && dirs+=("$file")
done
pinned biome check --error-on-warnings "${dirs[@]}"
