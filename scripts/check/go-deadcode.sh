#!/usr/bin/env bash
set -euo pipefail
usage="usage: go-deadcode.sh   from any directory; fails when deadcode -test ./... over apps/api reports any function no main or test reaches"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }
here=$(CDPATH='' cd -- "$(dirname "$0")" >/dev/null 2>&1 && pwd)
module=$(CDPATH='' cd -- "$here/../../apps/api" >/dev/null 2>&1 && pwd) || { echo "go-deadcode: apps/api was not found beside $here/../.., so nothing was checked" >&2; exit 2; }
[ -f "$module/go.mod" ] || { echo "go-deadcode: $module/go.mod is missing, so nothing was checked" >&2; exit 2; }
root=$(CDPATH='' cd -- "$here/../.." >/dev/null 2>&1 && pwd)
bin=${DEADCODE_BIN:-$(CHECK_ROOT="$root" bash "$here/go-tool.sh" deadcode)} || { echo "go-deadcode: could not get deadcode, so nothing was checked" >&2; exit 2; }
cd "$module"
if ! found=$("$bin" -test ./...); then
  echo "go-deadcode: deadcode failed, so nothing was checked" >&2
  exit 2
fi
if [ -n "$found" ]; then
  printf '%s\n' "$found" >&2
  echo "go-deadcode: the functions above are unreachable from every main and every test; delete them, or call them from code that ships" >&2
  exit 1
fi
