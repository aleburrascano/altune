#!/usr/bin/env bash
set -euo pipefail
usage="usage: main-green.sh <summary file>   refuses (exit 1) while an open issue titled 'main red: ...' exists (the github bridge opens one when pr-checks fails on main and closes it when main is green again), unless the summary says Closes/Fixes/Resolves #<that issue>, which makes this PR the fix. Exit 2 on a bad call, 3 when the issues could not be listed, so a PR never opens on a guess"
[ $# = 1 ] || { echo "$usage" >&2; exit 2; }
summary=$1
[ -s "$summary" ] || { echo "land/main-green: $summary is missing or empty" >&2; exit 2; }
forge=${FORGE:-forge}
listed=$("$forge" issue list --state open --limit 200 --json number,title) ||
  { echo "land/main-green: could not list the open issues, so whether main is red is unknown" >&2; exit 3; }
numbers=$(jq -r '.[] | select(.title | startswith("main red:")) | .number' <<<"$listed") ||
  { echo "land/main-green: the issue list was not the JSON array of issues expected" >&2; exit 3; }
mapfile -t red <<<"$numbers"
[ -n "${red[0]}" ] || red=()
if [ ${#red[@]} -eq 0 ]; then
  echo "land/main-green: no open 'main red:' issue, so main is green"
  exit 0
fi
text=$(tr -d '\r' <"$summary")
for n in "${red[@]}"; do
  if grep -qiE "\b(close[sd]?|fix(e[sd])?|resolve[sd]?):?[[:space:]]+#$n\b" <<<"$text"; then
    echo "land/main-green: main is red (#$n) and this PR closes it, so it is the fix"
    exit 0
  fi
done
echo "land/main-green: main is red, so no PR opens until it is fixed. Open: $(printf '#%s ' "${red[@]}")" >&2
echo "land/main-green: fix main first with a PR whose summary says 'Closes #${red[0]}', or wait for the bridge to close the issue when pr-checks passes on main" >&2
exit 1
