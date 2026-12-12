#!/usr/bin/env bash
export name="ios script self-tests"
export tiers="ci"
export inputs="apps/ios/scripts apps/ios/checks"
export needs="bash"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
mapfile -t tests < <(git ls-files 'apps/ios/scripts/__tests__/*.test.sh' 'apps/ios/checks/__tests__/*.test.sh')
run_tests_parallel "${tests[@]}"
