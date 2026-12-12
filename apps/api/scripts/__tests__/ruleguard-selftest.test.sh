#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
here=$PWD
root=$(cd "$here/../../.." && pwd)
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

pin=$(awk -F= '$1 == "golangci_version" { sub(/^v/, "", $2); print $2; exit }' "$root/scripts/runner/go-tools.sh")
mkdir -p "$work/bin"
cat >"$work/bin/golangci-lint" <<'SH'
#!/usr/bin/env bash
[ "$1" != --version ] || { echo "golangci-lint has version ${STUB_VERSION} built with go1.27.4 from 4142a21e on 2026-12-09T12:11:09Z"; exit 0; }
printf 'cache=%s args=%s\n' "$GOLANGCI_LINT_CACHE" "$*" >>"$STUB_LOG"
[ -z "${STUB_OUT:-}" ] || cat "$STUB_OUT"
exit "${STUB_RC:-0}"
SH
chmod +x "$work/bin/golangci-lint"

new_repo() {
  repo=$work/repo
  rm -rf "$repo"
  mkdir -p "$repo/apps/api/scripts" "$repo/scripts/runner" "$repo/apps/api/_rules"
  cp "$here/ruleguard-selftest.sh" "$repo/apps/api/scripts/"
  cp "$root/scripts/runner/golangci-cache.sh" "$root/scripts/runner/go-tools.sh" "$root/scripts/runner/require-golangci.sh" "$repo/scripts/runner/"
  cat >"$repo/apps/api/_rules/r.rules" <<'RULES'
package gorules

import "github.com/quasilyte/go-ruleguard/dsl"

func alpha(m dsl.Matcher) {
	m.Match(`a()`).
		Report("use alpha")
}

func beta(m dsl.Matcher) {
	m.Match(`b()`).
		Report("use beta")
}
RULES
  for rule in alpha beta; do
    add_fixture "$rule" probe p.go
    add_fixture "$rule" nearmiss n.go
  done
  git -C "$repo" init -q
  : >"$work/findings"
  : >"$work/log"
}

add_fixture() {
  local rule=$1 kind=$2 file=$3 base=${4:-apps/api/_rules}
  mkdir -p "$repo/$base/testdata/ruleguard/$rule/$kind"
  printf 'package %s\n\nvar x = 1\n' "$kind" >"$repo/$base/testdata/ruleguard/$rule/$kind/$file"
}

finding() {
  printf '%s:4:2: ruleguard: %s (gocritic)\n\tsource\n\t^\n' "$1" "$2" >>"$work/findings"
}

both_flagged() {
  finding _rules/testdata/ruleguard/alpha/probe/p.go "use alpha"
  finding _rules/testdata/ruleguard/beta/probe/p.go "use beta"
}

run() {
  : >"$work/log"
  (cd "$repo" && PATH="$work/bin:$PATH" STUB_OUT="$work/findings" STUB_LOG="$work/log" STUB_VERSION="$pin" env "$@" bash apps/api/scripts/ruleguard-selftest.sh 2>&1)
}

t() {
  local want=$1 name=$2 contains=$3; shift 3
  local out rc=0
  out=$(run "$@") || rc=$?
  if [ "$rc" != "$want" ] || ! grep -qF -- "$contains" <<<"$out"; then
    echo "FAIL $name: exit $rc (want $want), output: $out"
    fail=1
  fi
}

new_repo
both_flagged
t 0 "every probe flagged and every near miss clean passes" "2 rules, every probe is flagged and every near miss is clean"
grep -q 'cache=.*/repo/.cache/golangci-lint-[0-9a-f]\{16\} args=run --config .golangci.strict.yml --enable-only gocritic' "$work/log" \
  || { echo "FAIL the lint ran without the rules-keyed cache and the strict config: $(cat "$work/log")"; fail=1; }

new_repo
both_flagged
t 3 "an older golangci-lint first on PATH fails before any rule is tested" "go-tools.sh pins v$pin" STUB_VERSION=2.13.2
grep -q 'args=run' "$work/log" && { echo "FAIL the stale golangci-lint still ran a lint: $(cat "$work/log")"; fail=1; }

new_repo
both_flagged
rm -rf "$repo/apps/api/_rules/testdata/ruleguard/beta/probe"
t 1 "a rule with no probe fails" "rule beta: no probe"

new_repo
both_flagged
rm -rf "$repo/apps/api/_rules/testdata/ruleguard/alpha/nearmiss"
t 1 "a rule with no near miss fails" "rule alpha: no near miss"

new_repo
finding _rules/testdata/ruleguard/alpha/probe/p.go "use alpha"
t 1 "a probe the rule does not flag fails and names the missing m.Import" "rule beta: probe _rules/testdata/ruleguard/beta/probe/p.go is not flagged by it"

new_repo
finding _rules/testdata/ruleguard/alpha/probe/p.go "use alpha"
finding _rules/testdata/ruleguard/beta/probe/p.go "use alpha"
t 1 "a probe flagged only by another rule's message fails" "rule beta: probe _rules/testdata/ruleguard/beta/probe/p.go is not flagged by it"

new_repo
both_flagged
finding _rules/testdata/ruleguard/alpha/nearmiss/n.go "use alpha"
t 1 "a near miss that is flagged fails" "rule alpha: near miss _rules/testdata/ruleguard/alpha/nearmiss/n.go is flagged but must pass"

new_repo
both_flagged
finding _rules/testdata/ruleguard/beta/nearmiss/n.go "something else"
t 1 "a near miss flagged by any rule fails" "rule beta: near miss _rules/testdata/ruleguard/beta/nearmiss/n.go is flagged but must pass"

new_repo
both_flagged
add_fixture alpha probe second.go
t 1 "every probe file needs its own finding" "rule alpha: probe _rules/testdata/ruleguard/alpha/probe/second.go is not flagged by it"

new_repo
rm -rf "$repo/apps/api/_rules/testdata/ruleguard/alpha/probe"
add_fixture alpha probe p.go apps/api/search
finding search/testdata/ruleguard/alpha/probe/p.go "use alpha"
finding _rules/testdata/ruleguard/beta/probe/p.go "use beta"
t 0 "a probe in another package's testdata folder counts, so a rule on a package's internal types keeps its fixtures beside it" "2 rules"

new_repo
both_flagged
printf 'package probe\n' >"$repo/apps/api/_rules/testdata/ruleguard/alpha/probe/unit.go"
t 0 "a probe folder file that holds only a package clause is the unit the test files are named after, not a probe" "2 rules"

new_repo
both_flagged
printf 'package probe\n' >"$repo/apps/api/_rules/testdata/ruleguard/beta/probe/p.go"
t 1 "a probe folder with only package clauses has no probe" "rule beta: its probe folder holds only package clauses"

new_repo
both_flagged
printf 'package probe\n\nvar x = 1\n' >"$repo/apps/api/_rules/testdata/ruleguard/alpha/probe/unit.go"
t 1 "a probe folder file with code in it must be flagged" "rule alpha: probe _rules/testdata/ruleguard/alpha/probe/unit.go is not flagged by it"

new_repo
both_flagged
t 3 "a lint run that cannot start fails loudly and tests nothing" "no rule was tested" STUB_RC=3

new_repo
printf 'package gorules\n' >"$repo/apps/api/_rules/r.rules"
t 3 "a rules file with no rule function is an error, not a pass" "no rule function"

new_repo
cat >"$repo/apps/api/_rules/r.rules" <<'RULES'
package gorules

import "github.com/quasilyte/go-ruleguard/dsl"

func alpha(m dsl.Matcher) {
	m.Match(`a()`).
		Report(
			"use alpha")
}
RULES
rm -rf "$repo/apps/api/_rules/testdata/ruleguard/beta"
t 1 "a Report text split across lines is refused, since findings could not be told apart" "rule alpha: no Report"

new_repo
both_flagged
cat >>"$repo/apps/api/_rules/r.rules" <<'RULES'

func gamma(mm dsl.Matcher) {
	mm.Match(`c()`).
		Report("use gamma")
}
RULES
t 1 "a rule whose Matcher parameter is not named m is still found, and still needs fixtures" "rule gamma: no probe"

new_repo
finding _rules/testdata/ruleguard/alpha/probe/p.go "use alpha"
finding _rules/testdata/ruleguard/beta/probe/p.go "x"
cat >>"$repo/apps/api/_rules/r.rules" <<'RULES'

func helper() {
	Report("x")
}
RULES
t 1 "a Report text in a plain function after a rule is not that rule's message" "rule beta: probe _rules/testdata/ruleguard/beta/probe/p.go is not flagged by it"

new_repo
finding _rules/testdata/ruleguard/alpha/probe/p.go "use alpha"
finding _rules/testdata/ruleguard/beta/probe/p.go "z"
printf '\tReport("z")\n' >"$repo/apps/api/_rules/s.rules"
t 1 "a Report text at the top of the next rules file is not the last rule's message" "rule beta: probe _rules/testdata/ruleguard/beta/probe/p.go is not flagged by it"

new_repo
both_flagged
cat >>"$repo/apps/api/_rules/r.rules" <<'RULES'

func gamma(m *dsl.Matcher) {
	m.Match(`c()`).
		Report("use gamma")
}
RULES
t 3 "a Matcher function the reader cannot parse is an error, not a rule that goes untested" "so a rule would go untested"

new_repo
both_flagged
cat >>"$repo/apps/api/_rules/r.rules" <<'RULES'

func gamma(
	m dsl.Matcher,
) {
	m.Match(`c()`).
		Report("use gamma")
}
RULES
t 3 "a rule whose signature spans lines is counted, so it cannot go untested" "so a rule would go untested"

new_repo
both_flagged
add_fixture removed probe p.go
t 1 "fixtures of a rule that no longer exists are reported" "belong to no rule"

new_repo
finding _rules/testdata/ruleguard/alpha/probe/p.go "use alpha"
printf 'level=warning msg="typecheck: broken fixture"\n' >>"$work/findings"
t 1 "a lint warning is shown next to the failure it explains" "broken fixture"

new_repo
rm -rf "$repo/apps/api/_rules"
t 3 "a checkout with no rules folder is an error" "no .rules files"

[ $fail = 0 ] && echo "ruleguard-selftest.test.sh: all cases pass"
exit $fail
