#!/usr/bin/env bash
export name="client-mutate.sh self-test"
export tiers="ci"
export inputs="scripts/check/client-mutate.sh scripts/check/__tests__/client-mutate.test.sh scripts/runner/worktree-deps.sh apps/expo/jest.mutate.config.js apps/expo/stryker.config.json apps/expo/package.json apps/expo/package-lock.json"
export needs="node jq"
export deps="apps/expo"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/__tests__/client-mutate.test.sh
