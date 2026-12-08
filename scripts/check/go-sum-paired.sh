#!/usr/bin/env bash
set -euo pipefail
usage="usage: go-sum-paired.sh BASE_REF   run inside a checkout: fails when a go.sum changes between BASE_REF and HEAD and the go.mod beside it does not change in that range (a local golangci-lint run adds about 400 tool-module hashes to go.sum); exit 0 pass, 1 fail, 2 usage"
[ $# = 1 ] || { echo "$usage" >&2; exit 2; }
base=$1
root=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "go-sum-paired: not inside a git checkout, so nothing was checked" >&2; exit 2; }
cd "$root"

changed=$(git diff --name-only --no-renames "$base" HEAD) || { echo "go-sum-paired: cannot diff $base..HEAD; fetch the base first" >&2; exit 2; }

errors=0
while IFS= read -r sum; do
  case $sum in
    go.sum | */go.sum) ;;
    *) continue ;;
  esac
  mod=${sum%go.sum}go.mod
  if ! grep -qxF -- "$mod" <<<"$changed"; then
    echo "go-sum-paired: $sum changed in $base..HEAD but $mod did not: a go.sum change needs its go.mod change in the same range. Fix: git checkout $base -- $sum (then rerun, or change $mod if a dependency really moved)"
    errors=$((errors + 1))
  fi
done <<<"$changed"

[ "$errors" = 0 ] || { echo "go-sum-paired: $errors go.sum file(s) changed without their go.mod"; exit 1; }
echo "go-sum-paired: every go.sum change in $base..HEAD comes with its go.mod"
