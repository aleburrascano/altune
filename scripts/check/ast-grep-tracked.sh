#!/usr/bin/env bash
set -euo pipefail

usage="usage: ast-grep-tracked.sh <path>...  runs ast-grep scan on every tracked .ts .tsx .js .mjs .cjs .swift file under the paths; the files are listed through git because a directory scan skips anything a .ignore or .gitignore names, and that would switch every rule off for that file"
[ $# -gt 0 ] || { echo "$usage" >&2; exit 2; }
root=$(cd "$(dirname "$0")/../.." && pwd)

list=$(mktemp)
trap 'rm -f "$list"' EXIT
git ls-files -z -- "$@" >"$list"
mapfile -d '' -t tracked <"$list"

files=()
for file in "${tracked[@]}"; do
  case "$file" in
    *.ts | *.tsx | *.js | *.mjs | *.cjs | *.swift) [ -f "$file" ] && files+=("$file") ;;
  esac
done
[ "${#files[@]}" -gt 0 ] || { echo "ast-grep-tracked: no tracked source files under: $*" >&2; exit 1; }

exec bash "$root/scripts/check/mise-run.sh" ast-grep scan -c "$root/sgconfig.yml" "${files[@]}"
