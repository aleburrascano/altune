#!/usr/bin/env bash
set -euo pipefail
usage="usage: check-files.sh [ROOT]   prints one line per check file, <id><TAB><path>, from scripts/check/checks/, every apps/*/checks/ and every packages/*/checks/ of ROOT (default: the git checkout); a root check's id is its file name without .sh, a project check's id is its project folder and file name without .sh (apps/api/vet), so ids are unique and are the keys of scripts/check/timings"
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }
root=${1:-$(git rev-parse --show-toplevel)} || exit 3
cd "$root" || { echo "check-files: $root is not a folder, so no check was listed" >&2; exit 3; }

stray=0
for file in scripts/check/checks/* apps/*/checks/* packages/*/checks/*; do
  [ -f "$file" ] || continue
  case $file in
    *.sh | */README.md) ;;
    *) echo "check-files: $file is in a checks/ folder but does not end in .sh, so the runner would never run it; rename it to $file.sh" >&2; stray=1 ;;
  esac
done
[ "$stray" = 0 ] || exit 1

for file in scripts/check/checks/*.sh apps/*/checks/*.sh packages/*/checks/*.sh; do
  [ -f "$file" ] || continue
  case $file in
    scripts/check/checks/*) id=$(basename "$file" .sh) ;;
    *) id=${file/\/checks\//\/}; id=${id%.sh} ;;
  esac
  printf '%s\t%s\n' "$id" "$file"
done
