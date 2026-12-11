#!/usr/bin/env bash
set -euo pipefail
[ $# = 1 ] || { echo "usage: check-report.sh <review report file>" >&2; exit 2; }
report=$1
[ -s "$report" ] || { echo "land/check-report: $report is missing or empty" >&2; exit 2; }
clean=$(tr -d '\r' <"$report")
if grep -q '^[[:space:]]*```' <<<"$clean"; then
  echo "land/check-report: the report holds a code fence; paste the review agent's reply as plain lines" >&2
  exit 1
fi
if grep -q '^## ' <<<"$clean"; then
  echo "land/check-report: the report holds a '## ' heading, which would end CI's ## Review section early; use ### inside the report" >&2
  exit 1
fi
covered=$(awk '/^HEAD:/{v=$2} END{print v}' <<<"$clean")
grep -qE '^[0-9a-f]{7,40}$' <<<"$covered" || { echo "land/check-report: the report has no HEAD: <sha> line (found '$covered')" >&2; exit 1; }
verdict=$(awk 'NF{v=$0} END{gsub(/[[:space:]]+$/, "", v); print v}' <<<"$clean")
[ "$verdict" = "VERDICT: approve" ] || { echo "land/check-report: the report ends with '$verdict', not 'VERDICT: approve': fix the blockers and review again" >&2; exit 1; }
head=$(git rev-parse HEAD)
case $head in
  "$covered"*) ;;
  *)
    full=$(git rev-parse --verify --quiet "$covered^{commit}" || true)
    same=$(bash "$(dirname "$0")/../../../../scripts/check/same-patch.sh" "${LAND_REMOTE:-gitea}/main" "${full:-$covered}" "$head" 2>&1) || {
      echo "land/check-report: the report covers $covered but HEAD is $head, and $same: review the new head" >&2
      exit 1
    } ;;
esac
