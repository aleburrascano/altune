#!/usr/bin/env bash
set -uo pipefail
usage="usage: close-keywords.sh [--numbers] <PR title> < <PR body>"
numbers=0
if [ "${1:-}" = --numbers ]; then numbers=1; shift; fi
[ $# = 1 ] || { echo "$usage" >&2; exit 2; }
forge=${FORGE:-$(command -v forge || echo /home/ubuntu/.local/bin/forge)}
closing='(close|closes|closed|fix|fixes|fixed|resolve|resolves|resolved)'
start='(^|[[:space:]]|[[(])'
text="$1"$'\n'"$(cat)"
refs=$(grep -oiE "${start}${closing}:? #[0-9]+" <<<"$text" | grep -oiE "${closing}:? #[0-9]+" | awk '!seen[$NF]++')
if [ "$numbers" = 1 ]; then
  grep -oE '[0-9]+$' <<<"$refs" | sort -un
  exit 0
fi
cross=$(grep -oiE "${start}${closing}:? [^ ]+/[^ ]+#[0-9]+" <<<"$text")
while IFS= read -r phrase; do
  [ -n "$phrase" ] || continue
  echo "::warning::close-keywords cannot check '${phrase#* }' because it names another repo; check that issue by hand"
done <<<"$cross"
rc=0
while IFS= read -r phrase; do
  [ -n "$phrase" ] || continue
  n=${phrase##*#}
  if ! ticket=$("$forge" issue view "$n" --json body); then
    echo "::error::close-keywords could not read issue #$n, so its unticked rows were not checked; the PR closes it with '$phrase'"
    rc=1
    continue
  fi
  if ! issue_body=$(jq -r '.body // ""' <<<"$ticket"); then
    echo "::error::close-keywords could not parse issue #$n, so its unticked rows were not checked; the PR closes it with '$phrase'"
    rc=1
    continue
  fi
  open_rows=$(grep -cE '^[[:space:]]*[-*] \[ \]' <<<"$issue_body")
  if [ "$open_rows" -gt 0 ]; then
    echo "::error::PR closes issue #$n with '$phrase', but #$n still has $open_rows unticked '- [ ]' row(s). Tick them, or write 'Refs #$n' if this PR only contributes to it."
    rc=1
  else
    echo "close-keywords: '$phrase' closes #$n, which has no unticked rows"
  fi
done <<<"$refs"
exit $rc
