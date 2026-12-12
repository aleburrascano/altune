#!/usr/bin/env bash
set -uo pipefail

script=$(cd "$(dirname "$0")/.." && pwd)/update-wire-contracts.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fail=0

out=$(cd "$work" && GIT_CEILING_DIRECTORIES=$work bash "$script" 2>&1) && rc=0 || rc=$?
[ "$rc" = 2 ] || { echo "FAIL outside a checkout exits $rc, not 2: $out"; fail=1; }
grep -qF "not inside a git checkout" <<<"$out" || { echo "FAIL the refusal names the cause: $out"; fail=1; }

git init -qb main "$work/repo"
mkdir -p "$work/repo/apps/api"
out=$(cd "$work/repo" && bash "$script" 2>&1) && rc=0 || rc=$?
[ "$rc" = 1 ] || { echo "FAIL a checkout with no jsoncontract importer exits $rc, not 1: $out"; fail=1; }
grep -qF "nothing to update" <<<"$out" || { echo "FAIL the empty case is named: $out"; fail=1; }

[ "$fail" = 0 ] && echo "update-wire-contracts.test.sh: both refusals hold"
exit "$fail"
