#!/usr/bin/env bash
export name="scripts/check self-tests (the two mutation suites have their own checks)"
export tiers="ci"
export inputs="."
export needs="node"
export deps=". apps/expo packages/design-tokens"
. "$(dirname "$0")/../lib.sh"
mapfile -t tests < <(git ls-files 'scripts/check/__tests__/*.test.sh' | grep -vE '/(ci-precheck|pre-push|client-mutate|go-mutate)\.test\.sh$')
run_tests_parallel "${tests[@]}"
