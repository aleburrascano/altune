#!/usr/bin/env bash
set -uo pipefail

script=$(cd "$(dirname "$0")/.." && pwd)/timings-from-log.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fail=0

mkdir -p "$work/scripts/check/checks" "$work/apps/api/checks"
for pair in scripts/check/checks/alpha.sh:Alpha\ proof apps/api/checks/vet.sh:go-api\ vet\ \(whole\ module\) scripts/check/checks/beta.sh:Beta\ proof scripts/check/checks/kept.sh:Kept\ proof scripts/check/checks/fresh.sh:Fresh\ proof; do
  printf '#!/usr/bin/env bash\nexport name="%s"\nexport tiers="ci"\n' "${pair#*:}" >"$work/${pair%%:*}"
done
printf 'kept 77\ngone 5\nalpha 300\n' >"$work/scripts/check/timings"

esc=$(printf '\033')
cr=$(printf '\r')
{
  printf 'precheck (1)\tUNKNOWN STEP\t2026-12-12T09:06:38.6026872Z ok    Alpha proof (10s)%s\n' "$cr"
  printf 'precheck (1)\tUNKNOWN STEP\t2026-12-12T09:06:38.6026872Z ok    Beta proof (cached: its inputs are unchanged since it last passed)\n'
  printf 'precheck (1)\tUNKNOWN STEP\t2026-12-12T09:06:38.6026872Z ok    go-api vet (whole module) (120s)\n'
  printf 'precheck (1)\tUNKNOWN STEP\t2026-12-12T09:06:38.6026872Z SKIP  Fresh proof: could not run\n'
} >"$work/one.log"
{
  printf '%s[32mok%s[0m    Alpha proof (30s)\n' "$esc" "$esc"
  printf 'ok    Alpha proof (20s)\n'
  printf 'ok    Beta proof (0s)\n'
  printf 'ok    an unrelated line (99s)\n'
} >"$work/two.log"

out=$(TIMINGS_ROOT="$work" bash "$script" "$work/one.log" "$work/two.log" 2>&1) || { echo "FAIL two logs exit non-zero: $out"; fail=1; }
want=$(printf 'apps/api/vet 120\nkept 77\nalpha 20\nbeta 1')
[ "$out" = "$want" ] || { echo "FAIL weights differ, want:"; echo "$want"; echo "got:"; echo "$out"; fail=1; }

rc=0
out=$(TIMINGS_ROOT="$work" bash "$script" 2>&1) || rc=$?
[ "$rc" = 2 ] || { echo "FAIL no log exits $rc, not 2"; fail=1; }
grep -q '^usage:' <<<"$out" || { echo "FAIL no log prints no usage: $out"; fail=1; }

rc=0
out=$(TIMINGS_ROOT="$work" bash "$script" "$work/missing.log" 2>&1) || rc=$?
[ "$rc" = 2 ] || { echo "FAIL a missing log exits $rc, not 2"; fail=1; }
grep -qF "missing.log" <<<"$out" || { echo "FAIL the missing log is not named: $out"; fail=1; }

printf '#!/usr/bin/env bash\nexport tiers="ci"\n' >"$work/scripts/check/checks/nameless.sh"
rc=0
out=$(TIMINGS_ROOT="$work" bash "$script" "$work/one.log" 2>&1) || rc=$?
[ "$rc" = 1 ] || { echo "FAIL a check with no name exits $rc, not 1"; fail=1; }
grep -qF "nameless.sh" <<<"$out" || { echo "FAIL the nameless check is not named: $out"; fail=1; }

[ "$fail" = 0 ] && echo "timings-from-log.test.sh: medians per check id, kept and dropped weights, cached lines ignored, bad input refused"
exit "$fail"
