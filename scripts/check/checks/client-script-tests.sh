#!/usr/bin/env bash
export name="mobile script, lint rule, eslint config and jest config tests"
export tiers="ci"
export inputs="client/scripts client/eslint client/eslint.config.js client/eslint.config.test.js client/jest.config.js client/jest.config.test.js client/package.json"
export needs="node"
export deps="client"
. "$(dirname "$0")/../lib.sh"
cd client
mapfile -t files < <(git ls-files "scripts/__tests__/*.test.mjs" "eslint/rules/__tests__/*.test.js")
[ ${#files[@]} -eq 0 ] || node --test "${files[@]}"
heavy node --test eslint.config.test.js
heavy node --test jest.config.test.js
