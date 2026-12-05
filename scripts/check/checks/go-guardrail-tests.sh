#!/usr/bin/env bash
export name="go-api guardrail script self-tests"
export tiers="ci"
export inputs="apps/api/scripts scripts/runner/go-tools.sh"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd apps/api
go_pin
mapfile -t tests < <(git ls-files 'scripts/__tests__/*.test.sh')
run_tests_parallel "${tests[@]}"
