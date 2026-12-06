#!/usr/bin/env bash
set -uo pipefail

SPEC=apps/api/openapi.json
README=apps/ios/src/README.md
LAYOUT_NAMES='^(layout|screen|component|widget|template|ui|view|blocks)$'

usage() {
  echo "usage: client-dynamic-layout.sh [openapi.json [readme]]" >&2
  echo "fails when a response schema carries a layout field ($LAYOUT_NAMES) that the Dynamic table in $README does not list" >&2
  exit 2
}

[ $# -le 2 ] || usage
spec=${1:-$SPEC}
readme=${2:-$README}

[ -f "$spec" ] || { echo "client-dynamic-layout: $spec: no such file" >&2; exit 2; }
[ -f "$readme" ] || { echo "client-dynamic-layout: $readme: no such file" >&2; exit 2; }
command -v jq >/dev/null || { echo "client-dynamic-layout: jq is not installed" >&2; exit 2; }

found=$(jq -r --arg re "$LAYOUT_NAMES" '
  [paths] | .[]
  | select(length >= 2 and .[-2] == "properties" and (.[-1] | type == "string") and (.[-1] | test($re)))
  | map(tostring) | join(".")
  | sub("^components\\.schemas\\."; "") | sub("\\.properties\\."; ".")
' "$spec") || { echo "client-dynamic-layout: $spec is not valid JSON" >&2; exit 2; }

listed=$(awk '
  /^Dynamic:/ { on = 1; next }
  /^Device-only/ { on = 0 }
  on && /^\|/ { gsub(/[| `]/, " "); print $1 }
' "$readme")

status=0
while IFS= read -r field; do
  [ -n "$field" ] || continue
  grep -qxF -- "$field" <<<"$listed" && continue
  echo "client-dynamic-layout: $spec has the layout field $field; the client draws its own screens, so drop it from the API, or list it in the Dynamic table of $readme with the reason"
  status=1
done <<<"$found"
exit $status
