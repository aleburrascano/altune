#!/usr/bin/env bash
set -uo pipefail

script=$(cd "$(dirname "$0")/.." && pwd)/check-files.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fail=0

mkdir -p "$work/scripts/check/checks" "$work/apps/api/checks" "$work/packages/icons/checks"
for f in scripts/check/checks/lone.sh apps/api/checks/vet.sh packages/icons/checks/check.sh; do : >"$work/$f"; done
: >"$work/apps/api/checks/README.md"

out=$(bash "$script" "$work" 2>&1) || { echo "FAIL a clean tree lists: $out"; fail=1; }
want=$(printf 'lone\tscripts/check/checks/lone.sh\napps/api/vet\tapps/api/checks/vet.sh\npackages/icons/check\tpackages/icons/checks/check.sh')
[ "$out" = "$want" ] || { echo "FAIL listing differs: $out"; fail=1; }

: >"$work/apps/api/checks/stray"
rc=0
out=$(bash "$script" "$work" 2>&1) || rc=$?
[ "$rc" = 1 ] || { echo "FAIL a check file without .sh exits $rc, not 1"; fail=1; }
grep -qF "apps/api/checks/stray" <<<"$out" || { echo "FAIL the stray file is not named: $out"; fail=1; }

[ "$fail" = 0 ] && echo "check-files.test.sh: discovery lists every check and refuses a file without .sh"
exit "$fail"
