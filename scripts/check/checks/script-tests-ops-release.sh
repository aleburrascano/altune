#!/usr/bin/env bash
export name="scripts/ops, scripts/release and uptime self-tests"
export tiers="ci"
export inputs="scripts/ops scripts/release scripts/check/temp-cleanup.sh scripts/check/__tests__/temp-cleanup.test.sh"
export needs="node"
export deps="."
. "$(dirname "$0")/../lib.sh"
mapfile -t tests < <(git ls-files 'scripts/ops/__tests__/*.test.sh' 'scripts/ops/uptime/__tests__/*.test.sh' 'scripts/ops/telemetry/__tests__/*.test.sh' 'scripts/release/*/__tests__/*.test.sh')
run_tests_parallel "${tests[@]}"
