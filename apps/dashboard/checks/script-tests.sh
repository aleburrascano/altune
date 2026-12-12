#!/usr/bin/env bash
export name="dashboard script self-tests"
export tiers="ci"
export inputs="apps/dashboard/scripts"
export needs="node"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
mapfile -t tests < <(git ls-files 'apps/dashboard/scripts/__tests__/*.test.sh')
run_tests_parallel "${tests[@]}"
