#!/usr/bin/env bash
set -uo pipefail

dir=$(cd "$(dirname "$0")/.." && pwd)
fail=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
unset GITHUB_REF GITHUB_OUTPUT INTEGRATION

repo=$work/repo
mkdir -p "$repo/apps/api/scripts" "$work/bin"
cp "$dir/test-shard.sh" "$dir/affected-packages.sh" "$dir/log-test-reads.sh" "$repo/apps/api/scripts/"
script=$repo/apps/api/scripts/test-shard.sh

mod=example.com/api
persistence=$mod/search/internal/adapters/persistence
{
  echo "$mod"
  echo "$mod/big"
  echo "$persistence"
  for k in 1 2 3 4 5 6 7 8; do echo "$mod/small$k"; done
} >"$work/packages.txt"
printf './big 100\n./search/internal/adapters/persistence 8\n' >"$repo/apps/api/scripts/test-timings"
printf 'apps/api/deploy/* none\napps/api/small6/*.go ./small1\n' >"$repo/apps/api/scripts/test-reads"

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
    if [ -n "${STUB_OPENS:-}" ]; then
      mkdir -p "$TEST_READS_DIR$PWD/small1"
      echo "open $STUB_OPENS" >"$TEST_READS_DIR$PWD/small1/reads"
    fi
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
  echo "import $mod $mod/small7"
  echo "import $mod/big $persistence"
  echo "import $mod/small2 $mod/small1"
  echo "import $mod/small3 $mod/small2"
  echo "import $mod/small4 $mod/big"
  echo "import $mod/small5 $mod/small6"
  echo "import $mod/small7 $mod/small6"
  echo "import $mod/small8 $mod/small7"
} >"$graph"

run() { PATH="$work/bin:$PATH" STUB_PACKAGES="${STUB_PACKAGES:-$work/packages.txt}" STUB_GRAPH="$graph" STUB_LOG="$work/go.log" bash "$script" "$@" 2>&1; }
listed() { run "$@" | grep -v '^selected: '; }
t() {
  local want=$1 name=$2 contains=$3; shift 3
  local out rc=0
  out=$(run "$@") || rc=$?
  if [ "$rc" != "$want" ] || ! grep -qF -- "$contains" <<<"$out"; then
    echo "FAIL $name: exit $rc (want $want), output: $out"
    fail=1
  fi
}
go_test_line() { grep -qE "^test -race -shuffle=on -count=1 -exec [^ ]*/log-test-reads.sh $1" "$work/go.log"; }

t 2 "no argument prints the usage" "usage: test-shard.sh"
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
go_test_line ".*$persistence" || { echo "FAIL the race, shuffled, uncached run must include the owned package: $(cat "$work/go.log")"; fail=1; }
[ "$(grep -c -- ' -v ' "$work/go.log")" = 1 ] || { echo "FAIL the proof runs once: $(cat "$work/go.log")"; fail=1; }
[ "$(wc -l <"$work/go.log")" = 1 ] || { echo "FAIL the owning shard runs go test once, not twice: $(cat "$work/go.log")"; fail=1; }

: >"$work/go.log"
out=$(run 1/3)
grep -q "proving" <<<"$out" && { echo "FAIL a shard without the persistence package must not run the proof"; fail=1; }
[ "$(grep -c -- ' -v ' "$work/go.log")" = 0 ] || { echo "FAIL no proof run outside the owning shard"; fail=1; }

STUB_TEST_RC=3 t 3 "a red go test fails the shard" "test-shard: 4 of 11 packages, shard 2 of 3" 2/3
STUB_TEST_RC=3 t 3 "a red go test fails a shard without the proof" "shard 1 of 3" 1/3
STUB_PROOF=silent t 1 "a proof that finds no passing integration test fails the shard" "proving" 2/3
t 3 "a shard with no package fails loudly" "owns no package" 12/12

g() { git -C "$repo" -c user.email=t@example.com -c user.name=t -c commit.gpgsign=false "$@"; }
git init -qb main "$repo"
mkdir -p "$repo/apps/api/small1" "$repo/apps/api/small6" "$repo/apps/api/big/testdata" "$repo/apps/api/deploy" "$repo/apps/api/search/internal/adapters/persistence"
printf 'module example.com/api\n' >"$repo/apps/api/go.mod"
for file in small1/a.go small6/a.go big/testdata/in.json deploy/run.sh search/internal/adapters/persistence/p.go; do printf 'x\n' >"$repo/apps/api/$file"; done
g add -A
g commit -qm base
g switch -qc change

t 0 "no changed file selects no package and runs no test" "no Go package is affected since main" --related main
[ "$(listed --list --related main | wc -l)" = 0 ] || { echo "FAIL a branch equal to its base lists no package"; fail=1; }
[ "$(listed --plan main)" = 'go_shards=[]' ] || { echo "FAIL a branch equal to its base plans no shard: $(run --plan main)"; fail=1; }

printf 'y\n' >>"$repo/apps/api/small1/a.go"
g commit -qam "small1 changes"
want=$(printf '%s\n' "$mod/small1" "$mod/small2" "$mod/small3")
[ "$(listed --list --related main)" = "$want" ] || { echo "FAIL a changed package selects itself and every importer, transitively: $(run --list --related main)"; fail=1; }
: >"$work/go.log"
t 0 "a related run says how many packages it runs" "3 of 11 packages, affected since main" --related main
go_test_line "$mod/small1 $mod/small2 $mod/small3$" || { echo "FAIL a related run uses the same race, shuffled, uncached go test line as a shard: $(cat "$work/go.log")"; fail=1; }
[ "$(listed --plan main)" = 'go_shards=[{"shard":"1/1","packages":"./small1 ./small2 ./small3"}]' ] || { echo "FAIL three light packages fit one shard: $(run --plan main)"; fail=1; }

out=$(GITHUB_REF=refs/heads/main listed --plan main)
[ "$(jq length <<<"${out#go_shards=}")" = 5 ] || { echo "FAIL main plans five shards whatever changed: $out"; fail=1; }
planned=$(jq -r '.[].packages' <<<"${out#go_shards=}" | tr ' ' '\n' | sed "s|^\.|$mod|" | sort)
[ "$planned" = "$(sort "$work/packages.txt")" ] || { echo "FAIL the planned shards together must hold every package once: $planned"; fail=1; }
GITHUB_OUTPUT=$work/output run --plan main >/dev/null
[ "$(cat "$work/output")" = 'go_shards=[{"shard":"1/1","packages":"./small1 ./small2 ./small3"}]' ] || { echo "FAIL the plan is appended to GITHUB_OUTPUT: $(cat "$work/output")"; fail=1; }
t 0 "a base that does not exist plans every package" "all 11 Go packages: git diff against no-such-ref failed" --plan no-such-ref

g switch -q main
g switch -qc reader
printf 'y\n' >>"$repo/apps/api/small6/a.go"
g commit -qam "small6 changes"
grep -qx "$mod/small1" <<<"$(listed --list --related main)" || { echo "FAIL a related run includes the packages whose tests read the file: $(run --list --related main)"; fail=1; }
g switch -q change

: >"$work/go.log"
t 0 "named packages run" "2 of 11 packages, named by the caller" --packages "./small1 ./small2"
go_test_line "$mod/small1 $mod/small2$" || { echo "FAIL named packages use the same go test line: $(cat "$work/go.log")"; fail=1; }
t 0 "named packages that include persistence prove the integration tests ran, with no need to say INTEGRATION" "proving the integration tests really ran" --packages "./small1 ./search/internal/adapters/persistence"
STUB_PROOF=silent t 1 "and fail when they did not" "proving" --packages "./search/internal/adapters/persistence"
t 2 "a package that does not exist is refused" "$mod/gone is not a package" --packages "./small1 ./gone"
t 2 "an empty list is refused" "usage: test-shard.sh" --packages ""

: >"$work/go.log"
STUB_OPENS=../small1/a.go t 0 "a test that opens its own package passes" "selects the package that opened it" --packages ./small1
STUB_OPENS=../search/internal/adapters/persistence/p.go t 1 "a test that opens a file nothing says it reads fails the run" "small1 opened apps/api/search/internal/adapters/persistence/p.go" --packages ./small1

printf 'y\n' >>"$repo/apps/api/search/internal/adapters/persistence/p.go"
g commit -qam "persistence changes"
: >"$work/go.log"
t 0 "a related run that includes persistence skips the proof without INTEGRATION" "test-shard:" --related main
[ "$(grep -c -- ' -v ' "$work/go.log")" = 0 ] || { echo "FAIL no proof without INTEGRATION=1"; fail=1; }
: >"$work/go.log"
INTEGRATION=1 t 0 "a related run that includes persistence proves the integration tests ran under INTEGRATION" "proving the integration tests really ran" --related main
[ "$(grep -c -- ' -v ' "$work/go.log")" = 1 ] || { echo "FAIL the proof runs once under INTEGRATION=1: $(cat "$work/go.log")"; fail=1; }

printf 'y\n' >>"$repo/apps/api/go.mod"
g commit -qam "go.mod changes"
[ "$(listed --list --related main | wc -l)" = 11 ] || { echo "FAIL a changed go.mod selects every package"; fail=1; }

g switch -q main
g switch -qc outside
printf 'y\n' >>"$repo/apps/api/deploy/run.sh"
g commit -qam "a file no test uses"
t 0 "a change no test uses runs no test and says so" "selected: 0 of 11 Go packages" --related main

t 2 "--related without a base prints the usage" "usage: test-shard.sh" --related
t 2 "--related with a shard prints the usage" "usage: test-shard.sh" --related main 1/3

[ "$fail" = 0 ] && echo "test-shard tests ok"
exit "$fail"
