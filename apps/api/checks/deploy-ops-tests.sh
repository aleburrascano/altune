#!/usr/bin/env bash
export name="go-api deploy ops self-tests (deploy/ops/__tests__)"
export tiers="ci"
export inputs="apps/api/deploy apps/api/migrations"
export needs="docker"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/api
mapfile -t tests < <(git ls-files 'deploy/ops/__tests__/*.test.sh')
CHECK_TEST_JOBS=4 run_tests_parallel "${tests[@]}"
