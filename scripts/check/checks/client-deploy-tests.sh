#!/usr/bin/env bash
export name="client deploy self-tests"
export tiers="ci"
export inputs="apps/expo/deploy"
. "$(dirname "$0")/../lib.sh"
cd apps/expo
mapfile -t tests < <(git ls-files 'deploy/__tests__/*.test.sh')
run_tests_parallel "${tests[@]}"
