#!/usr/bin/env bash
set -euo pipefail
usage="usage: test-shard.sh [--list] I/N | --related BASE_REF | --packages 'PKG...' | test-shard.sh --plan BASE_REF   runs go test -race -shuffle=on -count=1 (INTEGRATION and DATABASE_URL come from the caller) on the packages shard I of N owns, on those affected-packages.sh --tests selects since BASE_REF, or on the named ones (./search/internal/domain), then, when the persistence package is among them, proves the integration tests really ran, then proves with affected-packages.sh --verify that a change to any tracked file the tests opened would select the package that opened it; --list prints the packages and runs nothing. Packages go to the least loaded shard, longest first, by the seconds in apps/api/scripts/test-timings (2 when unlisted). --plan deals the packages selected since BASE_REF ('all' selects every package) over as many shards as their seconds need, 5 for every package, prints go_shards=<JSON list of {shard, packages}> and appends it to GITHUB_OUTPUT; CI runs one job per entry"
full_shards=5
list=0
mode=shard
[ "${1:-}" != --list ] || { list=1; shift; }
case ${1:-} in
  --related | --packages | --plan)
    [ $# = 2 ] && [ -n "$2" ] || { echo "$usage" >&2; exit 2; }
    mode=${1#--}
    ;;
  *) [ $# = 1 ] || { echo "$usage" >&2; exit 2; } ;;
esac
spec=${*: -1}
if [ "$mode" = shard ]; then
  case $spec in
    [1-9]*/[1-9]*) ;;
    *) echo "test-shard: '$spec' is not I/N, for example 2/5" >&2; exit 2 ;;
  esac
  i=${spec%%/*}
  n=${spec##*/}
  case "$i$n" in
    *[!0-9]*) echo "test-shard: '$spec' is not I/N, for example 2/5" >&2; exit 2 ;;
  esac
  [ "$i" -le "$n" ] || { echo "test-shard: shard $i is past the last of $n" >&2; exit 2; }
fi

here=$(cd "$(dirname "$0")" && pwd)
timings=$here/test-timings
[ -f "$timings" ] || { echo "test-shard: $timings is missing" >&2; exit 3; }
cd "$here/.."

proof_package=./search/internal/adapters/persistence
proof_test=TestPostgresSearchHistoryRepo

module=$(go list -m)
all=$(go list ./...)
[ -n "$all" ] || { echo "test-shard: go list found no packages" >&2; exit 3; }

weighted() {
  awk -v mod="$module" -v tf="$timings" '
    BEGIN { while ((getline line < tf) > 0) { split(line, f, " "); w[f[1]] = f[2] } }
    $0 != "" {
      rel = "." substr($0, length(mod) + 1)
      print (rel in w ? w[rel] : 2), $0
    }' <<<"$1"
}

seconds_of() {
  weighted "$1" | awk '{ sum += $1 } END { print sum + 0 }'
}

deal() {
  weighted "$1" |
    sort -k1,1nr -k2,2 |
    awk -v n="$2" '
      BEGIN { for (s = 1; s <= n; s++) load[s] = 0 }
      {
        best = 1
        for (s = 2; s <= n; s++) if (load[s] < load[best]) best = s
        load[best] += $1
        print best, $2
      }' |
    sort -k1,1n -k2,2
}

plan() {
  local selected=$1 per_shard shards
  if [ -z "$selected" ]; then
    echo 'go_shards=[]'
    return 0
  fi
  per_shard=$(( ($(seconds_of "$all") + full_shards - 1) / full_shards ))
  shards=$(( ($(seconds_of "$selected") + per_shard - 1) / per_shard ))
  [ "$shards" -le "$full_shards" ] || shards=$full_shards
  deal "$selected" "$shards" | awk -v mod="$module" -v n="$shards" '
    { packages[$1] = packages[$1] (packages[$1] == "" ? "" : " ") "." substr($2, length(mod) + 1) }
    END {
      printf "go_shards=["
      for (s = 1; s <= n; s++) if (s in packages) {
        printf "%s{\"shard\":\"%d/%d\",\"packages\":\"%s\"}", sep, s, n, packages[s]
        sep = ","
      }
      print "]"
    }'
}

case $mode in
  plan)
    selected=$(bash "$here/affected-packages.sh" --tests "$spec")
    plan "$selected" | tee -a "${GITHUB_OUTPUT:-/dev/null}"
    exit 0
    ;;
  related)
    packages=$(bash "$here/affected-packages.sh" --tests "$spec")
    if [ -z "$packages" ]; then
      [ "$list" = 1 ] || echo "test-shard: no Go package is affected since $spec, so no test ran"
      exit 0
    fi
    what="affected since $spec"
    ;;
  packages)
    packages=
    for package in $spec; do
      package=$module${package#.}
      grep -qxF "$package" <<<"$all" || { echo "test-shard: $package is not a package of $module, so nothing was tested" >&2; exit 2; }
      packages+=${packages:+$'\n'}$package
    done
    [ -n "$packages" ] || { echo "$usage" >&2; exit 2; }
    what="named by the caller"
    ;;
  shard)
    packages=$(deal "$all" "$n" | awk -v i="$i" '$1 == i { print $2 }')
    what="shard $i of $n"
    ;;
esac

if [ "$list" = 1 ]; then
  [ -z "$packages" ] || echo "$packages"
  exit 0
fi
[ -n "$packages" ] || { echo "test-shard: shard $spec owns no package" >&2; exit 3; }

mapfile -t pkgs <<<"$packages"
echo "test-shard: ${#pkgs[@]} of $(wc -l <<<"$all") packages, $what"
prove=0
if { [ "$mode" != related ] || [ "${INTEGRATION:-}" = 1 ]; } && grep -qxF "$module${proof_package#.}" <<<"$packages"; then
  prove=1
fi

scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
export TEST_READS_DIR=$scratch/reads
go_test=(go test -race -shuffle=on -count=1 -exec "$here/log-test-reads.sh")

if [ "$prove" = 1 ]; then
  echo "test-shard: proving the integration tests really ran"
  log=$scratch/log
  rc=0
  "${go_test[@]}" -v "${pkgs[@]}" >"$log" 2>&1 || rc=$?
  if [ "$rc" != 0 ]; then
    cat "$log"
    exit "$rc"
  fi
  grep -E '^(ok|\?)[[:space:]]|^--- PASS: '"$proof_test" "$log" || true
  if ! grep -qE "^--- PASS: $proof_test" "$log"; then
    echo "test-shard: $proof_test did not pass in $proof_package" >&2
    exit 1
  fi
else
  "${go_test[@]}" "${pkgs[@]}"
fi
if [ -n "$(find "$TEST_READS_DIR" -name reads -type f 2>/dev/null | head -n 1)" ]; then
  bash "$here/affected-packages.sh" --verify "$TEST_READS_DIR"
else
  echo "test-shard: none of these packages has a test, so no file was read"
fi
