#!/usr/bin/env bash
set -euo pipefail

usage="usage: migration-banned.sh <file.sql>...  fails when a migration holds a TRUNCATE statement (squawk only has ban-truncate-cascade) or a DO block or a function or procedure body holding DDL or dynamic SQL (squawk does not read plpgsql bodies, so DDL inside one escapes every rule), ignoring SQL comments and string literals"
[ "$#" -gt 0 ] || { echo "$usage" >&2; exit 2; }

status=0
for file in "$@"; do
  [ -f "$file" ] || { echo "migration-banned: $file: not a regular file" >&2; status=1; continue; }
  hits=$(perl -0777 -ne '
    s{/\* .*? \*/ | -- [^\n]* | \x27 (?: [^\x27] | \x27\x27 )* \x27}{ }gxs;
    exit 3 if /\x27/;
    my %seen;
    while (/\$(\w*)\$(.*?)\$\1\$/gs) {
      print "BODY\n" if $2 =~ /\b(?:ALTER|DROP|TRUNCATE|RENAME|EXECUTE|CREATE\s+(?:UNIQUE\s+)?INDEX)\b/i && !$seen{BODY}++;
    }
    for my $stmt (split /;/) {
      print "TRUNCATE\n" if $stmt =~ /^\s*TRUNCATE\b/i && !$seen{TRUNCATE}++;
      print "DO\n" if $stmt =~ /^\s*DO\b/i && !$seen{DO}++;
    }
  ' "$file") || { echo "migration-banned: $file: scan failed" >&2; status=1; continue; }
  case "$hits" in
    *TRUNCATE*) echo "migration-banned: $file: TRUNCATE is not allowed in a migration; remove rows with DELETE in bounded batches from a job" >&2; status=1 ;;
  esac
  case "$hits" in
    *BODY*) echo "migration-banned: $file: a function or procedure body holds ALTER, DROP, TRUNCATE, RENAME, EXECUTE or CREATE INDEX; squawk cannot read bodies, so write the DDL as plain statements" >&2; status=1 ;;
  esac
  case "$hits" in
    *DO*) echo "migration-banned: $file: DO blocks are not allowed in a migration; squawk cannot read their bodies, so write the DDL as plain statements" >&2; status=1 ;;
  esac
done
exit "$status"
