#!/usr/bin/env bash
set -euo pipefail

usage="usage: migration-banned.sh <file.sql>...  fails when a migration holds a TRUNCATE statement (squawk only has ban-truncate-cascade) or a DO block or a function or procedure body that is a quoted string or holds DDL or dynamic SQL (squawk does not read plpgsql bodies, so DDL inside one escapes every rule), ignoring SQL comments and string literals"
[ "$#" -gt 0 ] || { echo "$usage" >&2; exit 2; }

status=0
for file in "$@"; do
  [ -f "$file" ] || { echo "migration-banned: $file: not a regular file" >&2; status=1; continue; }
  hits=$(perl -0777 -ne '
    my %seen;
    print "QUOTED\n" if /\bCREATE\s+(?:OR\s+REPLACE\s+)?(?:FUNCTION|PROCEDURE)\b[^;]*?\bAS\s+E?\x27/is;
    s{/\* .*? \*/ | -- [^\n]* | \x27 (?: [^\x27] | \x27\x27 )* \x27}{ }gxs;
    exit 3 if /\x27/;
    while (/\$([^\$\s;]*)\$(.*?)\$\1\$/gs) {
      print "BODY\n" if $2 =~ /\b(?:CREATE|ALTER|DROP|TRUNCATE|RENAME|EXECUTE|LOCK|GRANT|REVOKE|REINDEX|VACUUM|CLUSTER|REFRESH|COMMENT)\b/i && !$seen{BODY}++;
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
    *BODY*) echo "migration-banned: $file: a function or procedure body holds a CREATE, ALTER, DROP, TRUNCATE, RENAME, EXECUTE, LOCK, GRANT, REVOKE, REINDEX, VACUUM, CLUSTER, REFRESH or COMMENT statement; squawk cannot read bodies, so write the statement outside the function" >&2; status=1 ;;
  esac
  case "$hits" in
    *QUOTED*) echo "migration-banned: $file: a function or procedure body is a quoted string; squawk cannot read it, so use dollar quoting and keep DDL out of the body" >&2; status=1 ;;
  esac
  case "$hits" in
    *DO*) echo "migration-banned: $file: DO blocks are not allowed in a migration; squawk cannot read their bodies, so write the DDL as plain statements" >&2; status=1 ;;
  esac
done
exit "$status"
