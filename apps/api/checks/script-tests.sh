#!/usr/bin/env bash
export name="go-api guardrail script self-tests"
export tiers="ci"
export inputs="apps/api/scripts apps/api/checks scripts/runner/go-tools.sh"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
go_pin
mapfile -t tests < <(git ls-files 'apps/api/scripts/__tests__/*.test.sh' 'apps/api/checks/__tests__/*.test.sh' | grep -v '/mutate\.test\.sh$')
run_tests_parallel "${tests[@]}"
