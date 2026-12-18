#!/usr/bin/env bash
export name="go-api deploy ops self-tests a change affects (deploy/ops/__tests__, every test on main)"
export tiers="ci"
export inputs="apps/api/deploy apps/api/migrations scripts/check/affected-tests.sh"
export narrowed="1"
export needs="docker"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
mapfile -t tests < <(git ls-files 'apps/api/deploy/ops/__tests__/*.test.sh')
selected=$(bash scripts/check/affected-tests.sh apps/api/deploy "${tests[@]}")
[ -n "$selected" ] || exit 0
mapfile -t tests <<<"${selected//apps\/api\//}"
cd apps/api
CHECK_TEST_JOBS=4 run_tests_parallel "${tests[@]}"
