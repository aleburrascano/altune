#!/usr/bin/env bash
set -euo pipefail
usage="usage: deadcode.sh   from any directory; fails when deadcode -test ./... over apps/api reports any function no main or test reaches"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }
module=$(cd "$(dirname "$0")/.." >/dev/null 2>&1 && pwd) || { echo "deadcode: the apps/api folder was not found above $(dirname "$0"), so nothing was checked" >&2; exit 2; }
[ -f "$module/go.mod" ] || { echo "deadcode: $module/go.mod is missing, so nothing was checked" >&2; exit 2; }
cd "$module"
deadcode=golang.org/x/tools/cmd/deadcode@v0.53.0
if ! found=$(go run "$deadcode" -test ./...); then
  echo "deadcode: go run $deadcode failed, so nothing was checked" >&2
  exit 2
fi
if [ -n "$found" ]; then
  printf '%s\n' "$found" >&2
  echo "deadcode: the functions above are unreachable from every main and every test; delete them, or call them from code that ships" >&2
  exit 1
fi
