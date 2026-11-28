#!/usr/bin/env bash
set -uo pipefail

readers=${1:-scripts/library-table-readers.tsv}
src=services/go-api

[ -f "$readers" ] || { echo "library-table-readers: $readers: no such file" >&2; exit 2; }

owned=$(cd "$src" && go run ./scripts/lintarch --owned library) || { echo "library-table-readers: lintarch could not list the tables library owns" >&2; exit 2; }
tables=$(paste -sd'|' - <<<"$owned")
[ -n "$tables" ] || { echo "library-table-readers: lintarch found no table owned by library" >&2; exit 2; }

listed=$(cut -f1 "$readers" | grep -v '^$' | LC_ALL=C sort -u)
[ -n "$listed" ] || { echo "library-table-readers: no readers listed in $readers" >&2; exit 2; }

found=$(git grep -liE "(FROM|JOIN)[[:space:]]+(public\.)?($tables)([^a-z_]|\$)" -- "$src/*.go" ":(exclude)$src/internal/library" ":(exclude)*_test.go" | LC_ALL=C sort -u)

status=0
for f in $(comm -13 <(echo "$listed") <(echo "$found")); do
  echo "library-table-readers: $f reads a library table but is not listed in $readers; add it with the columns it reads" >&2
  status=1
done
for f in $(comm -23 <(echo "$listed") <(echo "$found")); do
  echo "library-table-readers: $f is listed in $readers but no longer reads a library table; remove it" >&2
  status=1
done
exit $status
