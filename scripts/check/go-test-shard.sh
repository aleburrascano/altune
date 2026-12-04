#!/usr/bin/env bash
set -euo pipefail
usage="usage: go-test-shard.sh [--list] I/N   runs the Go tests of the packages shard I of N owns (go test -race -shuffle=on -count=1; INTEGRATION and DATABASE_URL come from the caller), then, in the shard that owns the persistence package, proves the integration tests really ran; --list prints the shard's packages and runs nothing. Packages go to the least loaded shard, longest first, by the seconds in scripts/check/go-test-timings (2 when unlisted)"
list=0
if [ "${1:-}" = "--list" ]; then
  list=1
  shift
fi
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

here=$(cd "$(dirname "$0")" && pwd)
timings=$here/go-test-timings
[ -f "$timings" ] || { echo "go-test-shard: $timings is missing" >&2; exit 3; }
cd "$here/../../services/go-api"

proof_package=./internal/search/internal/adapters/persistence
proof_test=TestPostgresSearchHistoryRepo

module=$(go list -m)
all=$(go list ./...)
[ -n "$all" ] || { echo "go-test-shard: go list found no packages" >&2; exit 3; }

packages=$(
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
)

if [ "$list" = 1 ]; then
  [ -z "$packages" ] || echo "$packages"
  exit 0
fi
[ -n "$packages" ] || { echo "go-test-shard: shard $spec owns no package" >&2; exit 3; }

mapfile -t pkgs <<<"$packages"
echo "go-test-shard: shard $i of $n, ${#pkgs[@]} of $(wc -l <<<"$all") packages"
go test -race -shuffle=on -count=1 "${pkgs[@]}"

if grep -qxF "$module${proof_package#.}" <<<"$packages"; then
  echo "go-test-shard: proving the integration tests really ran"
  go test -count=1 -v -run "$proof_test" "$proof_package" | grep -E "^--- PASS: $proof_test"
fi
