#!/usr/bin/env bash
set -uo pipefail

spec_default=apps/api/openapi.json

usage() {
  echo "usage: api-contract.sh [SPEC_JSON]" >&2
  echo "fails when an operation of $spec_default declares no 503 response, or an integer or number query parameter declares no minimum or no maximum" >&2
  exit 2
}

[ $# -le 1 ] || usage
command -v jq >/dev/null 2>&1 || { echo "api-contract: jq is not installed" >&2; exit 2; }
if [ $# -eq 1 ]; then
  spec=$1
else
  root=$(git rev-parse --show-toplevel) || exit 2
  spec=$root/$spec_default
fi
[ -f "$spec" ] || { echo "api-contract: $spec is missing" >&2; exit 2; }
jq -e '.paths | type == "object" and length > 0' "$spec" >/dev/null 2>&1 || { echo "api-contract: $spec holds no paths, so there is nothing to check" >&2; exit 2; }

operations=".paths | to_entries[] | .key as \$path | .value | to_entries[]
  | select(.key | IN(\"get\", \"put\", \"post\", \"delete\", \"patch\", \"head\", \"options\", \"trace\"))
  | {path: \$path, method: (.key | ascii_upcase), op: .value}"

missing_503=$(jq -r "$operations | select(.op.responses | has(\"503\") | not) | \"\(.method) \(.path): declares no 503 response\"" "$spec") || exit 2
unbounded=$(jq -r "$operations | .method as \$m | .path as \$p | .op.parameters[]?
  | select(.in == \"query\" and ([.schema.type] | flatten | any(. == \"integer\" or . == \"number\")))
  | select((.schema | has(\"minimum\") and has(\"maximum\")) | not)
  | \"\(\$m) \(\$p): query parameter \(.name) declares no \(if .schema | has(\"minimum\") then \"\" else \"minimum\" end)\(if (.schema | has(\"minimum\") | not) and (.schema | has(\"maximum\") | not) then \" and \" else \"\" end)\(if .schema | has(\"maximum\") then \"\" else \"maximum\" end)\"" "$spec") || exit 2

status=0
if [ -n "$missing_503" ]; then
  printf '%s\n' "$missing_503"
  echo "api-contract: every operation reaches the database or a dependency, so every operation declares 503 (apispec.Build adds it; a route that declares its own 503 body keeps it)"
  status=1
fi
if [ -n "$unbounded" ]; then
  printf '%s\n' "$unbounded"
  echo "api-contract: a numeric query parameter declares its bounds with the minimum and maximum struct tags, and its handler reads it through httpserver.QueryInt with the same bounds"
  status=1
fi
[ $status = 0 ] && echo "api-contract: ok"
exit $status
