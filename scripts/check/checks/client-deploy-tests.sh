#!/usr/bin/env bash
export name="client deploy self-tests"
export tiers="ci"
export inputs="client/deploy"
. "$(dirname "$0")/../lib.sh"
cd client
mapfile -t tests < <(git ls-files 'deploy/__tests__/*.test.sh')
run_tests_parallel "${tests[@]}"
