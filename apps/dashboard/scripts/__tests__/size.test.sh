#!/usr/bin/env bash
set -uo pipefail

script=$(cd "$(dirname "$0")/.." && pwd)/size.mjs
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fail=0

printf '<script src="/overseer/a.js"></script>\n' >"$work/index.html"
printf 'console.log(1)\n' >"$work/a.js"

out=$(node "$script" "$work" 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 0 ] && grep -qF "total gzipped JS" <<<"$out"; } || { echo "FAIL a bundle under budget passes (exit $rc): $out"; fail=1; }

out=$(SIZE_BUDGET_BYTES=1 node "$script" "$work" 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 1 ] && grep -qF "over budget" <<<"$out"; } || { echo "FAIL a bundle over budget fails (exit $rc): $out"; fail=1; }

printf '<p>no scripts</p>\n' >"$work/index.html"
out=$(node "$script" "$work" 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 1 ] && grep -qF "references no JS files" <<<"$out"; } || { echo "FAIL an index with no scripts fails (exit $rc): $out"; fail=1; }

[ "$fail" = 0 ] && echo "size.test.sh: pass, over budget and empty index"
exit "$fail"
