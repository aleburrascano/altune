#!/usr/bin/env bash
export name="scripts/check self-tests (the two mutation suites have their own checks)"
export tiers="ci"
export inputs="scripts/check scripts/runner mise.toml biome.json sgconfig.yml rules apps/api/.golangci.strict.yml apps/api/_rules apps/api/go.mod apps/api/go.sum apps/api/scripts/lintnames apps/api/scripts/lintcomments apps/api/scripts/nocomments apps/ios/eslint.config.js apps/ios/eslint apps/ios/vendor apps/ios/package.json apps/ios/package-lock.json packages/design-tokens apps/web/src/generated apps/ios/src/shared/ui/core/theme .github .gitea"
export needs="node"
export deps=". apps/ios packages/design-tokens"
. "$(dirname "$0")/../lib.sh"
mapfile -t tests < <(git ls-files 'scripts/check/__tests__/*.test.sh' | grep -vE '/(ci-precheck|pre-push|client-mutate|go-mutate)\.test\.sh$')
run_tests_parallel "${tests[@]}"
