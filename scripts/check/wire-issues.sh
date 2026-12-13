#!/usr/bin/env bash
set -euo pipefail
usage="usage: wire-issues.sh [<pr number>]"
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }
pr=${1:-}
catalog=${WIRE_USAGE:-spec/wire/usage.json}
here=$(cd "$(dirname "$0")" && pwd)
forge=${FORGE:-$(command -v forge || echo /home/ubuntu/.local/bin/forge)}
[ -r "$catalog" ] || { echo "wire-issues: cannot read $catalog" >&2; exit 2; }
[ -x "$forge" ] || { echo "wire-issues: forge not found at $forge, so issue states cannot be read" >&2; exit 2; }

refs=$(jq -r '
  to_entries[] | .key as $field | .value
  | ((.pending // {}) | to_entries[] | ["pending", $field, .key, .value]),
    (if has("retire") then ["retire", $field, "server", .retire] else empty end)
  | @tsv' "$catalog")

read_forge() {
  local attempt
  for attempt in 1 2; do
    out=$("$forge" "$@" 2>&1) && return 0
    [[ $out == *"not found"* ]] && return 1
    [ "$attempt" = 2 ] || sleep "${WIRE_RETRY_SLEEP:-2}"
  done
  return 1
}

declare -A state
while IFS= read -r number; do
  [ -n "$number" ] || continue
  [[ $number =~ ^[0-9]+$ ]] || continue
  if read_forge issue view "$number" --json state; then
    state[$number]=$(jq -er '.state | ascii_downcase' <<<"$out") || {
      echo "wire-issues: forge answered for #$number but no state could be read from: $out" >&2
      exit 2
    }
  elif [[ $out == *"not found"* ]]; then
    state[$number]=missing
  else
    echo "wire-issues: could not read issue #$number, so no entry was checked: $out" >&2
    exit 2
  fi
done < <(cut -f4 <<<"$refs" | sed -n 's/^#//p' | sort -u)

closing=" "
if [ -n "$pr" ]; then
  read_forge pr view "$pr" --json title,body || { echo "wire-issues: could not read PR #$pr, so the issues it closes are unknown: $out" >&2; exit 2; }
  view=$out
  title=$(jq -er '.title // ""' <<<"$view") || { echo "wire-issues: no title in the answer for PR #$pr: $view" >&2; exit 2; }
  nums=$(jq -r '.body // ""' <<<"$view" | FORGE="$forge" bash "$here/close-keywords.sh" --numbers "$title") || { echo "wire-issues: could not parse the closing keywords of PR #$pr" >&2; exit 2; }
  closing=" $(tr '\n' ' ' <<<"$nums") "
fi

rc=0
checked=0
while IFS=$'\t' read -r kind field client ref; do
  [ -n "$kind" ] || continue
  checked=$((checked + 1))
  number=${ref#\#}
  if ! [[ $ref == \#* && $number =~ ^[0-9]+$ ]]; then
    echo "::error::$field $kind for $client names '$ref', which is not an issue number like \"#123\""
    rc=1
    continue
  fi
  if [ "${state[$number]}" = open ] && [[ $closing == *" $number "* ]]; then
    echo "::error::$field $kind for $client names #$number, which PR #$pr closes; drop the entry in this PR or write 'Refs #$number'"
    rc=1
    continue
  fi
  case ${state[$number]} in
    open) ;;
    closed)
      echo "::error::$field $kind for $client names #$number, which is closed; reopen it, name the issue that carries the work, or implement and drop the entry"
      rc=1
      ;;
    missing)
      echo "::error::$field $kind for $client names #$number, which was not found"
      rc=1
      ;;
    *)
      echo "::error::$field $kind for $client names #$number, whose state '${state[$number]}' is not open or closed"
      rc=1
      ;;
  esac
done <<<"$refs"
[ "$rc" = 0 ] && echo "wire-issues: $checked pending and retire entries name open issues"
exit "$rc"
