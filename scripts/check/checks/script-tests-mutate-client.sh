#!/usr/bin/env bash
export name="client-mutate.sh self-test"
export tiers="ci"
export inputs="scripts/check/client-mutate.sh scripts/check/__tests__/client-mutate.test.sh scripts/runner/worktree-deps.sh apps/ios/jest.mutate.config.js apps/ios/stryker.config.json apps/ios/package.json apps/ios/package-lock.json"
export needs="node jq"
export deps="apps/ios"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/__tests__/client-mutate.test.sh
