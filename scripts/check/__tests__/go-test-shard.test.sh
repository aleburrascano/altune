#!/usr/bin/env bash
set -uo pipefail

dir=$(cd "$(dirname "$0")/.." && pwd)
real=$dir/go-test-shard.sh
fail=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

repo=$work/repo
mkdir -p "$repo/scripts/check" "$repo/apps/api" "$work/bin"
cp "$real" "$repo/scripts/check/go-test-shard.sh"
script=$repo/scripts/check/go-test-shard.sh

mod=example.com/api
persistence=$mod/search/internal/adapters/persistence
{
  echo "$mod"
  echo "$mod/big"
  echo "$persistence"
  for k in 1 2 3 4 5 6 7 8; do echo "$mod/small$k"; done
} >"$work/packages.txt"
printf './big 100\n./search/internal/adapters/persistence 8\n' >"$repo/scripts/check/go-test-timings"

cat >"$work/bin/go" <<'SH'
#!/usr/bin/env bash
case $1 in
  list)
    case $2 in
      -m) echo "example.com/api" ;;
      -f) cat "$STUB_GRAPH" ;;
      *) cat "$STUB_PACKAGES" ;;
    esac
    ;;
  test)
    printf '%s\n' "$*" >>"$STUB_LOG"
    case " $* " in
      *" -v "*) [ "${STUB_PROOF:-pass}" = pass ] && echo "--- PASS: TestPostgresSearchHistoryRepo (0.1s)"; exit "${STUB_TEST_RC:-0}" ;;
    esac
    exit "${STUB_TEST_RC:-0}"
    ;;
esac
SH
chmod +x "$work/bin/go"

graph=$work/graph.txt
{
  echo "$mod $mod/small7"
  echo "$mod/big $persistence"
  echo "$persistence"
  echo "$mod/small1"
  echo "$mod/small2 $mod/small1"
  echo "$mod/small3 $mod/small2"
  echo "$mod/small4 $mod/big"
  echo "$mod/small5 $mod/small6"
  echo "$mod/small6"
  echo "$mod/small7 $mod/small6"
  echo "$mod/small8 $mod/small7"
} >"$graph"

run() { PATH="$work/bin:$PATH" STUB_PACKAGES="${STUB_PACKAGES:-$work/packages.txt}" STUB_GRAPH="$graph" STUB_LOG="$work/go.log" bash "$script" "$@" 2>&1; }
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
[ "$(wc -l <"$work/go.log")" = 1 ] || { echo "FAIL the owning shard runs go test once, not twice: $(cat "$work/go.log")"; fail=1; }

: >"$work/go.log"
out=$(run 1/3)
grep -q "proving" <<<"$out" && { echo "FAIL a shard without the persistence package must not run the proof"; fail=1; }
[ "$(grep -c -- ' -v ' "$work/go.log")" = 0 ] || { echo "FAIL no proof run outside the owning shard"; fail=1; }

STUB_TEST_RC=3 t 3 "a red go test fails the shard" "go-test-shard: shard" 2/3
STUB_PROOF=silent t 1 "a proof that finds no passing integration test fails the shard" "proving" 2/3
t 3 "a shard with no package fails loudly" "owns no package" 12/12

g() { git -C "$repo" -c user.email=t@example.com -c user.name=t -c commit.gpgsign=false "$@"; }
git init -qb main "$repo"
mkdir -p "$repo/apps/api/small1" "$repo/apps/api/big/testdata" "$repo/apps/api/deploy" "$repo/apps/api/search/internal/adapters/persistence"
printf 'module example.com/api\n' >"$repo/apps/api/go.mod"
printf 'x\n' >"$repo/apps/api/small1/a.go"
printf 'x\n' >"$repo/apps/api/big/testdata/in.json"
printf 'x\n' >"$repo/apps/api/deploy/run.sh"
printf 'x\n' >"$repo/apps/api/search/internal/adapters/persistence/p.go"
g add -A
g commit -qm base
g switch -qc change

t 0 "no changed file selects no package and runs no test" "no Go package changed since main" --related main
[ "$(run --list --related main | wc -l)" = 0 ] || { echo "FAIL a branch equal to its base lists no package"; fail=1; }

printf 'y\n' >>"$repo/apps/api/small1/a.go"
g commit -qam "small1 changes"
want=$(printf '%s\n' "$mod/small1" "$mod/small2" "$mod/small3")
[ "$(run --list --related main)" = "$want" ] || { echo "FAIL a changed package selects itself and every importer, transitively: $(run --list --related main)"; fail=1; }

g switch -q main
g switch -qc fan
mkdir -p "$repo/apps/api/small6"
printf 'x\n' >"$repo/apps/api/small6/a.go"
g add -A
g commit -qm "small6 changes"
want=$(printf '%s\n' "$mod" "$mod/small5" "$mod/small6" "$mod/small7" "$mod/small8")
[ "$(run --list --related main)" = "$want" ] || { echo "FAIL a package with two importers selects both, and each one's own importers: $(run --list --related main)"; fail=1; }
g switch -q change

printf 'y\n' >>"$repo/apps/api/big/testdata/in.json"
g commit -qam "a fixture changes"
want=$(printf '%s\n' "$mod/big" "$mod/small1" "$mod/small2" "$mod/small3" "$mod/small4")
[ "$(run --list --related main)" = "$want" ] || { echo "FAIL a changed fixture selects the package that owns it and its importers: $(run --list --related main)"; fail=1; }

: >"$work/go.log"
t 0 "a related run says how many packages it runs" "5 of 11 packages hold a change since main" --related main
grep -qE "^test -race -shuffle=on -count=1 $mod/big $mod/small1 $mod/small2 $mod/small3 $mod/small4$" "$work/go.log" || { echo "FAIL a related run uses the same race, shuffled, uncached go test line as a shard: $(cat "$work/go.log")"; fail=1; }
[ "$(grep -c -- ' -v ' "$work/go.log")" = 0 ] || { echo "FAIL the proof needs the integration tests, so a run without INTEGRATION skips it"; fail=1; }

printf 'y\n' >>"$repo/apps/api/search/internal/adapters/persistence/p.go"
g commit -qam "persistence changes"
: >"$work/go.log"
t 0 "a related run that includes persistence skips the proof without INTEGRATION" "go-test-shard:" --related main
[ "$(grep -c -- ' -v ' "$work/go.log")" = 0 ] || { echo "FAIL no proof without INTEGRATION=1"; fail=1; }
: >"$work/go.log"
INTEGRATION=1 t 0 "a related run that includes persistence proves the integration tests ran under INTEGRATION" "proving the integration tests really ran" --related main
[ "$(grep -c -- ' -v ' "$work/go.log")" = 1 ] || { echo "FAIL the proof runs once under INTEGRATION=1: $(cat "$work/go.log")"; fail=1; }

printf 'y\n' >>"$repo/apps/api/go.mod"
g commit -qam "go.mod changes"
[ "$(run --list --related main | wc -l)" = 11 ] || { echo "FAIL a changed go.mod selects every package"; fail=1; }

g switch -q main
g switch -qc outside
printf 'y\n' >>"$repo/apps/api/deploy/run.sh"
g commit -qam "a file outside every package"
grep -vxF "$mod" "$work/packages.txt" >"$work/no-root-packages.txt"
STUB_PACKAGES="$work/no-root-packages.txt" t 0 "a change outside every package selects nothing" "no Go package changed since main" --related main

t 3 "an unknown base is an error, not an empty selection" "git diff against no-such-ref failed" --related no-such-ref
t 2 "--related without a base prints the usage" "usage: go-test-shard.sh" --related
t 2 "--related with a shard prints the usage" "usage: go-test-shard.sh" --related main 1/3

exit "$fail"
