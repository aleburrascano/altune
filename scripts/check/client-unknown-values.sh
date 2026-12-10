#!/usr/bin/env bash
set -uo pipefail

SPEC=apps/api/openapi.json
CLIENT_SRC=apps/expo/src
README=apps/expo/src/shared/wire/README.md

usage() {
  echo "usage: client-unknown-values.sh [openapi.json [client-src-dir]]" >&2
  echo "fails when the client decodes a spec enum and no test is titled 'unknown <EnumName>'" >&2
  exit 2
}

[ $# -le 2 ] || usage
spec=${1:-$SPEC}
src=${2:-$CLIENT_SRC}
src=${src%/}

[ -f "$spec" ] || { echo "client-unknown-values: $spec: no such file" >&2; exit 2; }
[ -d "$src" ] || { echo "client-unknown-values: $src: no such directory" >&2; exit 2; }
command -v jq >/dev/null || { echo "client-unknown-values: jq is not installed" >&2; exit 2; }

enums=$(jq -r '.components.schemas | to_entries[] | select(.value.enum != null) | .key' "$spec") \
  || { echo "client-unknown-values: $spec is not valid JSON" >&2; exit 2; }
[ -n "$enums" ] || { echo "client-unknown-values: $spec has no enum schema; the spec layout changed, so update scripts/check/client-unknown-values.sh" >&2; exit 2; }

untested() {
  grep -rPzl --include='*.test.ts' --include='*.test.tsx' "\b(it|test)(\.each\([^)]*\))?\(\s*['\"\`][^'\"\`\n]*unknown $1\b" "$src" >/dev/null
}

used() {
  grep -rlF --include='*.ts' --include='*.tsx' --exclude='*.generated.ts' --exclude-dir=__tests__ "['$1']" "$src" >/dev/null
}

status=0
while IFS= read -r name; do
  used "$name" || continue
  untested "$name" && continue
  echo "client-unknown-values: the client decodes the spec enum $name, but no test is titled 'unknown $name'; add one that feeds a value the client does not know and expects the safe fallback ($README)"
  status=1
done <<<"$enums"
exit $status
