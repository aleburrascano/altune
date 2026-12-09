#!/usr/bin/env bash
set -euo pipefail

usage="usage: ast-grep-no-ignore.sh [repo-root]  fails when any tracked file holds an ast-grep ignore directive, because one trailing directive silences every rule on its line, the comment ban included"
if [ $# -gt 1 ]; then echo "$usage" >&2; exit 2; fi
root=${1:-.}
[ -d "$root" ] || { echo "ast-grep-no-ignore: $root is not a directory" >&2; exit 2; }

status=0
hits=$(git -C "$root" grep -n -e 'ast-grep-ignor[e]' -- . ':!node_modules') || status=$?
case "$status" in
  0) printf '%s\n' "$hits" >&2; echo "ast-grep-no-ignore: remove the directive and fix the finding it hides" >&2; exit 1 ;;
  1) exit 0 ;;
  *) echo "ast-grep-no-ignore: git grep failed (status $status)" >&2; exit 1 ;;
esac
