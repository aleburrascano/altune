#!/usr/bin/env bash
export name="scripts/codemod self-tests (move-api.sh and move-client.sh move a scratch repo, twice, and refuse a dirty tree)"
export tiers="ci"
export inputs="scripts/codemod"
export needs="go"
. "$(dirname "$0")/../lib.sh"
go_pin apps/api
mapfile -t tests < <(git ls-files 'scripts/codemod/__tests__/*.test.sh')
run_tests_parallel "${tests[@]}"
