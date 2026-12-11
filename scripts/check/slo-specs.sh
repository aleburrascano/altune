#!/usr/bin/env bash
set -euo pipefail

usage="usage: slo-specs.sh [dir]   checks the OpenSLO files in dir (default packages/slo): fails when oslo validate rejects a file, or when slo-specs.mjs finds a repo rule broken; runs both and reports both; OSLO_BIN names the oslo binary, else go-tool.sh builds the pinned one; exit 0 pass, 1 a file fails, 2 the check could not run"
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }

here=$(cd "$(dirname "$0")" && pwd)
root=${CHECK_ROOT:-$(cd "$here/../.." && pwd)}
dir=${1:-$root/packages/slo}
[ -d "$dir" ] || { echo "slo-specs: $dir is not a directory, so nothing was checked" >&2; exit 2; }

oslo=${OSLO_BIN:-}
if [ -z "$oslo" ]; then
  oslo=$(bash "$here/go-tool.sh" oslo) || { echo "slo-specs: could not build oslo, so nothing was checked" >&2; exit 2; }
fi

files=()
for file in "$dir"/*.yaml; do
  [ -f "$file" ] && files+=(-f "$file")
done
[ ${#files[@]} -gt 0 ] || { echo "slo-specs: $dir holds no .yaml file, so nothing was checked" >&2; exit 2; }

rc=0
echo "slo-specs: oslo validate on $((${#files[@]} / 2)) files in $dir"
oslo_rc=0
"$oslo" validate "${files[@]}" || oslo_rc=$?
[ "$oslo_rc" = 0 ] || { echo "slo-specs: oslo validate failed (exit $oslo_rc)" >&2; rc=1; }

rules_rc=0
node "$here/slo-specs.mjs" "$dir" || rules_rc=$?
case $rules_rc in
  0) ;;
  1) rc=1 ;;
  *) echo "slo-specs: the rule check could not run (exit $rules_rc), so it was not checked" >&2; exit 2 ;;
esac
exit "$rc"
