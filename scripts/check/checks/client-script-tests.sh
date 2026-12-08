#!/usr/bin/env bash
export name="mobile script, lint rule, eslint config and jest config tests"
export tiers="ci"
export inputs="apps/ios/scripts apps/ios/eslint apps/ios/eslint.config.js apps/ios/eslint.config.test.js apps/ios/jest.config.js apps/ios/jest.config.test.js apps/ios/package.json"
export needs="node"
export deps="apps/ios"
. "$(dirname "$0")/../lib.sh"
cd apps/ios
mapfile -t files < <(git ls-files "scripts/__tests__/*.test.mjs" "eslint/rules/__tests__/*.test.js")
heavy node --test "${files[@]}" eslint.config.test.js jest.config.test.js
