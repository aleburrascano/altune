#!/usr/bin/env bash
set -euo pipefail
usage="usage: go-test-shard.sh [--list] I/N | go-test-shard.sh [--list] --related BASE_REF   runs the Go tests of the packages shard I of N owns (go test -race -shuffle=on -count=1; INTEGRATION and DATABASE_URL come from the caller), then, in the shard that owns the persistence package, proves the integration tests really ran; --list prints the packages and runs nothing. Packages go to the least loaded shard, longest first, by the seconds in scripts/check/go-test-timings (2 when unlisted). --related runs the same go test line on the packages with a file changed since the merge base with BASE_REF and every package that imports one of them, tests included (a changed go.mod or go.sum selects every package); CI runs every shard, the push tier runs --related"
list=0
related=
while [ $# -gt 0 ]; do
  case $1 in
    --list) list=1; shift ;;
    --related)
      [ $# -ge 2 ] || { echo "$usage" >&2; exit 2; }
      related=$2
      shift 2
      ;;
    *) break ;;
  esac
done
spec=
i=
n=
if [ -n "$related" ]; then
  [ $# = 0 ] || { echo "$usage" >&2; exit 2; }
else
  [ $# = 1 ] || { echo "$usage" >&2; exit 2; }
  spec=$1
  case $spec in
    [1-9]*/[1-9]*) ;;
    *) echo "go-test-shard: '$spec' is not I/N, for example 2/5" >&2; exit 2 ;;
  esac
  i=${spec%%/*}
  n=${spec##*/}
  case "$i$n" in
    *[!0-9]*) echo "go-test-shard: '$spec' is not I/N, for example 2/5" >&2; exit 2 ;;
  esac
  [ "$i" -le "$n" ] || { echo "go-test-shard: shard $i is past the last of $n" >&2; exit 2; }
fi

here=$(cd "$(dirname "$0")" && pwd)
timings=$here/go-test-timings
[ -f "$timings" ] || { echo "go-test-shard: $timings is missing" >&2; exit 3; }
cd "$here/../../apps/api"

proof_package=./search/internal/adapters/persistence
proof_test=TestPostgresSearchHistoryRepo

module=$(go list -m)
all=$(go list ./...)
[ -n "$all" ] || { echo "go-test-shard: go list found no packages" >&2; exit 3; }

shard_packages() {
  awk -v mod="$module" -v tf="$timings" '
    BEGIN { while ((getline line < tf) > 0) { split(line, f, " "); w[f[1]] = f[2] } }
    {
      rel = "." substr($0, length(mod) + 1)
      print (rel in w ? w[rel] : 2), $0
    }' <<<"$all" |
    sort -k1,1nr -k2,2 |
    awk -v i="$i" -v n="$n" '
      BEGIN { for (s = 1; s <= n; s++) load[s] = 0 }
      {
        best = 1
        for (s = 2; s <= n; s++) if (load[s] < load[best]) best = s
        load[best] += $1
        if (best == i) print $2
      }' |
    sort
}

changed_package_of() {
  local dir
  dir=$(dirname "$1")
  while :; do
    if [ "$dir" = . ]; then
      grep -qxF "$module" <<<"$all" && echo "$module"
      return 0
    fi
    if grep -qxF "$module/$dir" <<<"$all"; then
      echo "$module/$dir"
      return 0
    fi
    dir=$(dirname "$dir")
  done
}

related_packages() {
  local files file seeds=()
  files=$(git -c core.quotePath=false diff --name-only --relative --merge-base "$related" -- .) ||
    { echo "go-test-shard: git diff against $related failed, so no package was selected" >&2; exit 3; }
  while IFS= read -r file; do
    case $file in
      '') ;;
      go.mod | go.sum) seeds+=("$all") ;;
      *) seeds+=("$(changed_package_of "$file")") ;;
    esac
  done <<<"$files"
  [ ${#seeds[@]} -gt 0 ] || return 0
  go list -f '{{.ImportPath}} {{join .Imports " "}} {{join .TestImports " "}} {{join .XTestImports " "}}' ./... |
    awk -v seeds="$(printf '%s\n' "${seeds[@]}")" '
      function reach(pkg,    k, count, users) {
        if (pkg in seen) return
        seen[pkg] = 1
        count = split(importers[pkg], users, " ")
        for (k = 1; k <= count; k++) reach(users[k])
      }
      { for (k = 2; k <= NF; k++) importers[$k] = importers[$k] " " $1 }
      END {
        count = split(seeds, start, "\n")
        for (k = 1; k <= count; k++) if (start[k] != "") reach(start[k])
        for (pkg in seen) print pkg
      }' |
    sort
}

if [ -n "$related" ]; then
  packages=$(related_packages)
  if [ -z "$packages" ]; then
    [ "$list" = 1 ] || echo "go-test-shard: no Go package changed since $related, so no test ran"
    exit 0
  fi
else
  packages=$(shard_packages)
fi

if [ "$list" = 1 ]; then
  [ -z "$packages" ] || echo "$packages"
  exit 0
fi
[ -n "$packages" ] || { echo "go-test-shard: shard $spec owns no package" >&2; exit 3; }

mapfile -t pkgs <<<"$packages"
if [ -n "$related" ]; then
  echo "go-test-shard: ${#pkgs[@]} of $(wc -l <<<"$all") packages hold a change since $related or import one that does"
else
  echo "go-test-shard: shard $i of $n, ${#pkgs[@]} of $(wc -l <<<"$all") packages"
fi
prove=0
if { [ -z "$related" ] || [ "${INTEGRATION:-}" = 1 ]; } && grep -qxF "$module${proof_package#.}" <<<"$packages"; then
  prove=1
fi

if [ "$prove" = 1 ]; then
  echo "go-test-shard: proving the integration tests really ran"
  log=$(mktemp)
  trap 'rm -f "$log"' EXIT
  rc=0
  go test -race -shuffle=on -count=1 -v "${pkgs[@]}" >"$log" 2>&1 || rc=$?
  if [ "$rc" != 0 ]; then
    cat "$log"
    exit "$rc"
  fi
  grep -E '^(ok|\?)[[:space:]]|^--- PASS: '"$proof_test" "$log" || true
  if ! grep -qE "^--- PASS: $proof_test" "$log"; then
    echo "go-test-shard: $proof_test did not pass in $proof_package" >&2
    exit 1
  fi
else
  go test -race -shuffle=on -count=1 "${pkgs[@]}"
fi
