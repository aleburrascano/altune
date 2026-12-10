#!/usr/bin/env bash
set -uo pipefail

README=apps/expo/src/README.md
TESTS_DIR=apps/expo/src

usage() {
  echo "usage: client-offline-list.sh [readme [tests-dir]]" >&2
  echo "fails when a row of the 'Works offline' table in $README has no test titled [offline:<id>], when such a test has no row, or when its file never turns the network off" >&2
  exit 2
}

[ $# -le 2 ] || usage
readme=${1:-$README}
tests=${2:-$TESTS_DIR}

[ -f "$readme" ] || { echo "client-offline-list: $readme: no such file" >&2; exit 2; }
[ -d "$tests" ] || { echo "client-offline-list: $tests: no such directory" >&2; exit 2; }

rows=$(awk '
  /^## Works offline/ { inside = 1; next }
  /^## / { inside = 0 }
  inside && match($0, /^\| `[a-z0-9-]+` *\|/) { id = substr($0, RSTART + 3); sub(/`.*/, "", id); print id }
' "$readme" | sort -u)

if [ -z "$rows" ]; then
  echo "client-offline-list: $readme has no row under '## Works offline'; a row starts with | \`<id>\` |"
  exit 1
fi

titled=$(grep -rnoE --include='*.ts' --include='*.tsx' "(it|test)(\.[a-z]+)?\(['\"\`]\[offline:[a-z0-9-]+\]" "$tests" || true)
ids=$(sed -E 's/.*\[offline:([a-z0-9-]+)\].*/\1/' <<<"$titled" | sort -u)
[ -n "$titled" ] || ids=""

status=0

while IFS= read -r id; do
  [ -n "$id" ] || continue
  grep -qxF -- "$id" <<<"$ids" || {
    echo "client-offline-list: the row '$id' in $readme has no test titled [offline:$id]; write one that turns the network off, or delete the row"
    status=1
  }
done <<<"$rows"

while IFS= read -r id; do
  [ -n "$id" ] || continue
  grep -qxF -- "$id" <<<"$rows" || {
    echo "client-offline-list: a test is titled [offline:$id] but $readme has no row '$id' under '## Works offline'; add the row or rename the test"
    status=1
  }
done <<<"$ids"

while IFS= read -r file; do
  [ -n "$file" ] || continue
  grep -qE "from '@testing/networkOff'" "$file" || {
    echo "client-offline-list: $file has an [offline:...] test but never imports networkOff from '@testing/networkOff', so nothing proves the network was off"
    status=1
  }
  titles=$(grep -c '\[offline:' "$file")
  calls=$(grep -c 'networkOff()' "$file")
  [ "$calls" -ge "$titles" ] || {
    echo "client-offline-list: $file has $titles [offline:...] tests but only $calls networkOff() calls, so a test runs with the network on"
    status=1
  }
done < <(cut -d: -f1 <<<"$titled" | sort -u)

exit $status
