#!/usr/bin/env bash
set -uo pipefail

dir=$(cd "$(dirname "$0")/.." && pwd)
real=$dir/go-test-shard.sh
fail=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

repo=$work/repo
mkdir -p "$repo/scripts/check" "$repo/services/go-api" "$work/bin"
cp "$real" "$repo/scripts/check/go-test-shard.sh"
script=$repo/scripts/check/go-test-shard.sh

mod=example.com/api
persistence=$mod/internal/search/internal/adapters/persistence
{
  echo "$mod"
  echo "$mod/big"
  echo "$persistence"
  for k in 1 2 3 4 5 6 7 8; do echo "$mod/small$k"; done
} >"$work/packages.txt"
printf './big 100\n./internal/search/internal/adapters/persistence 8\n' >"$repo/scripts/check/go-test-timings"

cat >"$work/bin/go" <<'SH'
#!/usr/bin/env bash
case $1 in
  list)
    if [ "$2" = "-m" ]; then echo "example.com/api"; else cat "$STUB_PACKAGES"; fi
    ;;
  test)
    printf '%s\n' "$*" >>"$STUB_LOG"
    case " $* " in
      *" -v "*) [ "${STUB_PROOF:-pass}" = pass ] && echo "--- PASS: TestPostgresSearchHistoryRepo (0.1s)"; exit 0 ;;
    esac
    exit "${STUB_TEST_RC:-0}"
    ;;
esac
SH
chmod +x "$work/bin/go"

run() { PATH="$work/bin:$PATH" STUB_PACKAGES="$work/packages.txt" STUB_LOG="$work/go.log" bash "$script" "$@" 2>&1; }
t() {
  local want=$1 name=$2 contains=$3; shift 3
  local out rc=0
  out=$(run "$@") || rc=$?
  if [ "$rc" != "$want" ] || ! grep -qF -- "$contains" <<<"$out"; then
    echo "FAIL $name: exit $rc (want $want), output: $out"
    fail=1
  fi
}

t 2 "no argument prints the usage" "usage: go-test-shard.sh"
t 2 "a spec without a slash is refused" "is not I/N"  3
t 2 "a zero shard is refused" "is not I/N" 0/3
t 2 "a letter in the spec is refused" "is not I/N" a/3
t 2 "a shard past the last is refused" "past the last of 3" 4/3

all=$(for i in 1 2 3; do run --list "$i/3"; done | sort)
[ "$all" = "$(sort "$work/packages.txt")" ] || { echo "FAIL the shards together must hold every package once: $all"; fail=1; }
[ "$(run --list 1/3)" = "$mod/big" ] || { echo "FAIL the heaviest package must be alone in the first shard: $(run --list 1/3)"; fail=1; }
[ "$(run --list 2/3 | wc -l)" = 4 ] || { echo "FAIL the 8-second package and three 2-second ones balance the third shard's 14 seconds:$(run --list 2/3)"; fail=1; }
[ "$(run --list 1/1 | wc -l)" = 11 ] || { echo "FAIL one shard of one holds all 11 packages"; fail=1; }

: >"$work/go.log"
t 0 "a green shard that owns the persistence package proves the integration tests ran" "proving the integration tests really ran" 2/3
grep -qE "^test -race -shuffle=on -count=1 .*$persistence" "$work/go.log" || { echo "FAIL the race, shuffled, uncached run must include the owned package: $(cat "$work/go.log")"; fail=1; }
[ "$(grep -c -- ' -v ' "$work/go.log")" = 1 ] || { echo "FAIL the proof runs once: $(cat "$work/go.log")"; fail=1; }

: >"$work/go.log"
out=$(run 1/3)
grep -q "proving" <<<"$out" && { echo "FAIL a shard without the persistence package must not run the proof"; fail=1; }
[ "$(grep -c -- ' -v ' "$work/go.log")" = 0 ] || { echo "FAIL no proof run outside the owning shard"; fail=1; }

STUB_TEST_RC=3 t 3 "a red go test fails the shard" "go-test-shard: shard" 2/3
STUB_PROOF=silent t 1 "a proof that finds no passing integration test fails the shard" "proving" 2/3
t 3 "a shard with no package fails loudly" "owns no package" 12/12

exit "$fail"
