#!/usr/bin/env bash
export name="mobile config and mock scripts pass biome lint and format (config-biome)"
export tiers="push ci"
export inputs="apps/expo biome.json mise.toml scripts/check/mise-run.sh"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
files=(apps/expo/*.js apps/expo/__mocks__/*.js apps/expo/eslint/*.js apps/expo/jest/*.js)
pinned biome check --error-on-warnings "${files[@]}"
