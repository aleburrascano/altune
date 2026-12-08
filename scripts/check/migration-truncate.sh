#!/usr/bin/env bash
set -euo pipefail

usage="usage: migration-truncate.sh <file.sql>...  fails when a migration holds a TRUNCATE statement outside SQL comments and string literals (squawk only has ban-truncate-cascade, so plain TRUNCATE needs this guard; the caller passes only non-contract migrations)"
[ "$#" -gt 0 ] || { echo "$usage" >&2; exit 2; }

status=0
for file in "$@"; do
  [ -f "$file" ] || { echo "migration-truncate: $file: not a regular file" >&2; status=1; continue; }
  hits=$(perl -0777 -ne '
    s{/\* .*? \*/ | -- [^\n]* | \x27 (?: [^\x27] | \x27\x27 )* \x27}{ }gxs;
    exit 3 if /\x27/;
    for my $stmt (split /;/) { print "yes\n" and last if $stmt =~ /^\s*TRUNCATE\b/i }
  ' "$file") || { echo "migration-truncate: $file: scan failed" >&2; status=1; continue; }
  if [ -n "$hits" ]; then
    echo "migration-truncate: $file: TRUNCATE needs expand-contract (rename the file to NNN_contract_<name>.sql once no running code needs the old rows)" >&2
    status=1
  fi
done
exit "$status"
