#!/usr/bin/env bash
export name="pre-push hook, CI entry and scripts/runner self-tests"
export tiers="ci"
export inputs="scripts .husky .github .claude/skills/land package.json"
export whole="these tests run the hooks and the CI entry, which call scripts from every script folder"
export needs="node"
export deps="."
. "$(dirname "$0")/../lib.sh"
mapfile -t tests < <(git ls-files 'scripts/runner/__tests__/*.test.sh' 'scripts/check/__tests__/ci-precheck.test.sh' 'scripts/check/__tests__/pre-push.test.sh' '.claude/skills/*/scripts/__tests__/*.test.sh')
run_tests_parallel "${tests[@]}"
