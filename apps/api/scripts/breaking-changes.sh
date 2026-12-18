#!/usr/bin/env bash
set -uo pipefail

oasdiff_version=v1.41.0
spec=apps/api/openapi.json
trailer=API-Break
err_level=3

usage() {
  echo "usage: breaking-changes.sh [BASE_REF]" >&2
  echo "fails when $spec breaks what BASE_REF's copy promised and no $trailer trailer in BASE_REF..HEAD declares it, or when a trailer declares a break that is not there" >&2
  exit 2
}

[ $# -le 1 ] || usage
root=$(git rev-parse --show-toplevel) || exit 2
cd "$root" || exit 2
default_base_ref() { git remote get-url gitea >/dev/null 2>&1 && git rev-parse --verify --quiet gitea/main >/dev/null && echo gitea/main || echo origin/main; }
base_ref=${1:-$(default_base_ref)}

for need in git go jq; do
  command -v "$need" >/dev/null 2>&1 || { echo "breaking-changes: $need is not installed" >&2; exit 2; }
done

tmp=$(mktemp -d) || exit 2
trap 'rm -rf "$tmp"' EXIT

if ! git cat-file -e "$base_ref:$spec" 2>/dev/null; then
  echo "breaking-changes: $base_ref has no $spec, so there is nothing to compare against"
  exit 0
fi
[ -f "$spec" ] || { echo "breaking-changes: $spec is missing" >&2; exit 2; }
git show "$base_ref:$spec" >"$tmp/base.json" || { echo "breaking-changes: cannot read $spec at $base_ref" >&2; exit 2; }

if ! git log --format='%(trailers:key='"$trailer"',valueonly,unfold)' "$base_ref..HEAD" >"$tmp/trailers.txt" 2>"$tmp/err.txt"; then
  echo "breaking-changes: cannot read the commits of $base_ref..HEAD:" >&2
  sed 's/^/    /' "$tmp/err.txt" >&2
  exit 2
fi

if cmp -s "$tmp/base.json" "$spec" && [ -z "$(tr -d '[:space:]' <"$tmp/trailers.txt")" ]; then
  echo "breaking-changes: ok, $spec keeps every promise of $base_ref (0 declared): it is the same file"
  exit 0
fi

oasdiff() {
  (cd "$tmp" && go run "github.com/oasdiff/oasdiff@$oasdiff_version" "$@")
}

if ! all=$(oasdiff breaking "$tmp/base.json" "$root/$spec" --format json 2>"$tmp/err.txt"); then
  echo "breaking-changes: oasdiff could not compare the specs:" >&2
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
    | select(($change.id | ascii_downcase) == $line
        or (($change.path | ascii_downcase) == $linePath
          and ($line | contains(($change.operation + " " + $change.path) | ascii_downcase))
          and ($line | contains($change.text | ascii_downcase))))
    | $change.fingerprint' <<<"$all"
}

declare -A declared=()
while IFS= read -r line; do
  [ -n "${line//[[:space:]]/}" ] || continue
  hits=$(matching "$line")
  if [ -z "$hits" ]; then
    echo "breaking-changes: FAIL $trailer trailer matches no breaking change: $line"
    echo "    fix: remove that trailer from its commit message; the break it declares is gone or was reworded"
    status=1
    continue
  fi
  while IFS= read -r fingerprint; do declared[$fingerprint]=1; done <<<"$hits"
done <"$tmp/trailers.txt"

undeclared=0
while IFS=$'\t' read -r fingerprint method path text; do
  [ -n "$fingerprint" ] || continue
  [ -z "${declared[$fingerprint]:-}" ] || continue
  undeclared=$((undeclared + 1))
  echo "breaking-changes: FAIL $method $path: $text"
  echo "    fix: undo the change so the spec still promises what $base_ref promised"
  echo "    or, if the break is intended, put this trailer at the end of a commit message on this branch:"
  echo "    $trailer: $method $path $text"
  status=1
done < <(jq -r --argjson level "$err_level" '.[] | select(.level == $level) | [.fingerprint, .operation, .path, .text] | @tsv' <<<"$all")

if [ "$status" = 0 ]; then
  echo "breaking-changes: ok, $spec keeps every promise of $base_ref (${#declared[@]} declared)"
fi
exit $status
