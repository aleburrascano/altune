#!/usr/bin/env bash
export name="scripts/dx self-tests"
export tiers="ci"
export inputs="scripts/dx"
export needs="node"
. "$(dirname "$0")/../lib.sh"
node --test 'scripts/dx/__tests__/*.test.mjs'
