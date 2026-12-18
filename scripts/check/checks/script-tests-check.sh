#!/usr/bin/env bash
export name="scripts/check self-tests (the two mutation suites have their own checks)"
export tiers="ci"
export inputs="."
export whole="four of these tests clone or read the whole checkout, and the tests of one script also run the others it calls"
export needs="node"
export deps=". apps/web packages/design-tokens"
. "$(dirname "$0")/../lib.sh"
mapfile -t tests < <(git ls-files 'scripts/check/__tests__/*.test.sh' | grep -vE '/(ci-precheck|pre-push)\.test\.sh$')
run_tests_parallel "${tests[@]}"
