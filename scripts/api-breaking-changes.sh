#!/usr/bin/env bash
set -uo pipefail

oasdiff_version=v1.41.0
spec=services/go-api/openapi.json
levels=services/go-api/oasdiff-levels.txt
allow=services/go-api/oasdiff-allow.txt
err_level=3

usage() {
  echo "usage: api-breaking-changes.sh [BASE_REF]" >&2
  echo "fails when $spec breaks what BASE_REF's copy promised and $allow does not allow it, or when an allow line matches no breaking change" >&2
  exit 2
}

[ $# -le 1 ] || usage
root=$(git rev-parse --show-toplevel) || exit 2
cd "$root" || exit 2
default_base_ref() { git remote get-url gitea >/dev/null 2>&1 && git rev-parse --verify --quiet gitea/main >/dev/null && echo gitea/main || echo origin/main; }
base_ref=${1:-$(default_base_ref)}

for need in git go jq; do
  command -v "$need" >/dev/null 2>&1 || { echo "api-breaking-changes: $need is not installed" >&2; exit 2; }
done
for file in "$spec" "$levels" "$allow"; do
  [ -f "$file" ] || { echo "api-breaking-changes: $file is missing" >&2; exit 2; }
done

tmp=$(mktemp -d) || exit 2
trap 'rm -rf "$tmp"' EXIT

if ! git cat-file -e "$base_ref:$spec" 2>/dev/null; then
  echo "api-breaking-changes: $base_ref has no $spec, so there is nothing to compare against"
  exit 0
fi
git show "$base_ref:$spec" >"$tmp/base.json" || { echo "api-breaking-changes: cannot read $spec at $base_ref" >&2; exit 2; }

oasdiff() {
  (cd "$tmp" && go run "github.com/oasdiff/oasdiff@$oasdiff_version" "$@")
}

if ! all=$(oasdiff breaking "$tmp/base.json" "$root/$spec" --severity-levels "$root/$levels" --format json 2>"$tmp/err.txt"); then
  echo "api-breaking-changes: oasdiff could not compare the specs:" >&2
  sed 's/^/    /' "$tmp/err.txt" >&2
  exit 2
fi

status=0

matching() {
  jq -r --arg line "${1,,}" --argjson level "$err_level" '
    ($line | [splits("\\s+")] | map(select(startswith("/"))) | .[0]) as $linePath
    | .[]
    | select(.level == $level)
    | . as $change
    | select(($change.path | ascii_downcase) == $linePath
        and ($line | contains(($change.operation + " " + $change.path) | ascii_downcase))
        and ($line | contains($change.text | ascii_downcase)))
    | $change.fingerprint' <<<"$all"
}

git show "$base_ref:$allow" >"$tmp/base-allow.txt" 2>/dev/null || : >"$tmp/base-allow.txt"

declare -A allowed=()
number=0
while IFS= read -r line || [ -n "$line" ]; do
  number=$((number + 1))
  [ -n "${line//[[:space:]]/}" ] || continue
  hits=$(matching "$line")
  if [ -z "$hits" ]; then
    if grep -qFx -- "$line" "$tmp/base-allow.txt"; then
      echo "api-breaking-changes: note: $allow line $number is already on $base_ref and matches no breaking change now, so delete it when you next touch the file: $line"
      continue
    fi
    echo "api-breaking-changes: FAIL $allow line $number matches no breaking change: $line"
    echo "    fix: delete that line; the break it allowed is gone or was reworded"
    status=1
    continue
  fi
  while IFS= read -r fingerprint; do allowed[$fingerprint]=1; done <<<"$hits"
done <"$allow"

unallowed=0
while IFS=$'\t' read -r fingerprint method path text; do
  [ -n "$fingerprint" ] || continue
  [ -z "${allowed[$fingerprint]:-}" ] || continue
  unallowed=$((unallowed + 1))
  echo "api-breaking-changes: FAIL $method $path: $text"
  echo "    fix: undo the change so the spec still promises what $base_ref promised"
  echo "    or, if the break is intended, add this exact line to $allow:"
  echo "    $method $path $text"
  status=1
done < <(jq -r --argjson level "$err_level" '.[] | select(.level == $level) | [.fingerprint, .operation, .path, .text] | @tsv' <<<"$all")

if ! oasdiff breaking "$tmp/base.json" "$root/$spec" --severity-levels "$root/$levels" --err-ignore "$root/$allow" --fail-on ERR >"$tmp/gate.txt" 2>&1; then
  if [ "$unallowed" = 0 ] && [ "$status" = 0 ]; then
    echo "api-breaking-changes: FAIL oasdiff reports a break this script could not match to an allow line:"
    sed 's/^/    /' "$tmp/gate.txt"
    status=1
  fi
fi

if [ "$status" = 0 ]; then
  echo "api-breaking-changes: ok, $spec keeps every promise of $base_ref (${#allowed[@]} allowed)"
fi
exit $status
