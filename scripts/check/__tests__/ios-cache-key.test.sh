#!/usr/bin/env bash
cd "$(dirname "$0")/../../.." || exit 1
workflow=$PWD/.github/workflows/pr-checks.yml
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

key=$(grep -F 'key: ios-build-' "$workflow")
[ -n "$key" ] || fail "pr-checks.yml has no ios-build cache key"
grep -qF "'spec/cases/**'" <<<"$key" || fail "the ios-build cache key does not hash spec/cases/**, so a change to a shared case file reuses a cached build: $key"

[ "$failures" = 0 ] || { echo "ios-cache-key tests: $failures failed"; exit 1; }
echo "ios-cache-key tests ok"
