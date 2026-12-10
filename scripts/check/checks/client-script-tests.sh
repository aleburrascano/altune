#!/usr/bin/env bash
export name="mobile script, lint rule, eslint config and jest config tests"
export tiers="ci"
export inputs="apps/expo/scripts apps/expo/eslint apps/expo/eslint.config.js apps/expo/eslint.config.test.js apps/expo/jest.config.js apps/expo/jest.config.test.js apps/expo/package.json"
export needs="node"
export deps="apps/expo"
. "$(dirname "$0")/../lib.sh"
cd apps/expo
mapfile -t files < <(git ls-files "scripts/__tests__/*.test.mjs" "eslint/rules/__tests__/*.test.js")
heavy node --test "${files[@]}" eslint.config.test.js jest.config.test.js
