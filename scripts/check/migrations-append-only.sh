#!/usr/bin/env bash
set -uo pipefail

usage="usage: migrations-append-only.sh <base-commit> [migrations-dir]  fails when the diff from <base-commit> modifies, renames or deletes a migration file (default dir apps/api/migrations); adding one is the only allowed change, because an applied migration is history"
if [ $# -lt 1 ] || [ $# -gt 2 ]; then echo "$usage" >&2; exit 2; fi
base=$1
dir=${2:-apps/api/migrations}
git rev-parse --verify --quiet "$base^{commit}" >/dev/null || { echo "migrations-append-only: $base is not a commit" >&2; exit 2; }

changes=$(git -c core.quotePath=false diff --name-status -M "$base" -- "$dir/*.sql") || { echo "migrations-append-only: git diff failed" >&2; exit 1; }

status=0
while IFS=$'\t' read -r kind first second; do
  case "$kind" in
    A | '') ;;
    M | T) echo "migrations-append-only: $first was modified: applied migrations are history; write a new migration"; status=1 ;;
    D) echo "migrations-append-only: $first was deleted: applied migrations are history; write a new migration"; status=1 ;;
    R*) echo "migrations-append-only: $first was renamed to $second: applied migrations are history; write a new migration"; status=1 ;;
    *) echo "migrations-append-only: $first has change type $kind: applied migrations are history; write a new migration"; status=1 ;;
  esac
done <<<"$changes"
exit "$status"
