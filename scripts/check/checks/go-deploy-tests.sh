#!/usr/bin/env bash
export name="go-api deploy self-tests (deploy/__tests__)"
export tiers="ci"
export inputs="services/go-api/deploy services/go-api/migrations"
export needs="docker"
. "$(dirname "$0")/../lib.sh"
cd services/go-api
mapfile -t tests < <(git ls-files 'deploy/__tests__/*.test.sh')
CHECK_TEST_JOBS=4 run_tests_parallel "${tests[@]}"
