#!/usr/bin/env bash
export name="apps/expo/scripts/mutate.sh self-test"
export tiers="ci"
export inputs="apps/expo/scripts/mutate.sh apps/expo/scripts/__tests__/mutate.test.sh scripts/runner/worktree-deps.sh apps/expo/jest.mutate.config.js apps/expo/stryker.config.json apps/expo/package.json apps/expo/package-lock.json"
export needs="node jq"
export deps="apps/expo"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash apps/expo/scripts/__tests__/mutate.test.sh
