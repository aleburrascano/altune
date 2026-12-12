#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/script-layout.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

new_repo() {
  local repo=$work/$1
  mkdir -p "$repo/scripts/check/__tests__"
  git -C "$repo" init -q
  printf '%s\n' '#!/usr/bin/env bash' 'echo ok' >"$repo/scripts/check/good.sh"
  printf '%s\n' '#!/usr/bin/env bash' 'echo ok' >"$repo/scripts/check/__tests__/good.test.sh"
  printf '%s\n' 'Checks the repo.' >"$repo/scripts/check/README.md"
  printf '%s\n' 'bash scripts/check/good.sh' >"$repo/Makefile"
  echo "$repo"
}

run_in() {
  git -C "$1" add -A
  (cd "$1" && bash "$script" 2>&1)
}

expect_pass() {
  local desc=$1 repo=$2 out
  out=$(run_in "$repo") || { fail "$desc: expected a pass, got: $out"; return; }
}

expect_fail() {
  local desc=$1 repo=$2 pattern=$3 out
  if out=$(run_in "$repo"); then fail "$desc: expected a failure, it passed"; return; fi
  grep -qE "$pattern" <<<"$out" || fail "$desc: output lacks /$pattern/: $out"
}

repo=$(new_repo clean)
expect_pass "a clean layout" "$repo"

repo=$(new_repo no-readme)
rm "$repo/scripts/check/README.md"
expect_fail "rule 1: a folder with no README" "$repo" 'rule 1: scripts/check holds scripts but has no README'

repo=$(new_repo empty-readme)
printf '\n' >"$repo/scripts/check/README.md"
expect_fail "rule 1: a README with an empty line 1" "$repo" 'rule 1: .*README.md line 1 is empty'

repo=$(new_repo loose)
printf '%s\n' '#!/usr/bin/env bash' >"$repo/scripts/loose.sh"
expect_fail "rule 2: a script loose at scripts/" "$repo" 'rule 2: scripts/loose.sh sits loose'

repo=$(new_repo no-test)
printf '%s\n' '#!/usr/bin/env bash' >"$repo/scripts/check/untested.sh"
printf '%s\n' 'bash scripts/check/untested.sh' >>"$repo/Makefile"
expect_fail "rule 3: a script with no test" "$repo" 'rule 3: scripts/check/untested.sh has no test'

repo=$(new_repo outside-test-scope)
mkdir -p "$repo/scripts/runner"
printf '%s\n' '#!/usr/bin/env bash' >"$repo/scripts/runner/untested.sh"
printf '%s\n' 'Sets up the runner.' >"$repo/scripts/runner/README.md"
printf '%s\n' 'bash scripts/runner/untested.sh' >>"$repo/Makefile"
expect_pass "rule 3 does not yet apply to folders outside its scope" "$repo"

repo=$(new_repo shared-test)
printf '%s\n' '#!/usr/bin/env bash' >"$repo/scripts/check/second.sh"
printf '%s\n' 'bash scripts/check/second.sh' >>"$repo/Makefile"
printf '%s\n' '#!/usr/bin/env bash' 'bash second.sh' >"$repo/scripts/check/__tests__/good.test.sh"
expect_pass "rule 3: a test that names the script counts" "$repo"

repo=$(new_repo near-miss-test)
printf '%s\n' '#!/usr/bin/env bash' >"$repo/scripts/check/changes.sh"
printf '%s\n' 'bash scripts/check/changes.sh' >>"$repo/Makefile"
printf '%s\n' '#!/usr/bin/env bash' 'bash api-breaking-changes.sh' >"$repo/scripts/check/__tests__/good.test.sh"
expect_fail "rule 3: a test naming x-changes.sh is not a test of changes.sh" "$repo" 'rule 3: scripts/check/changes.sh has no test'

repo=$(new_repo near-miss-caller)
printf '%s\n' '#!/usr/bin/env bash' >"$repo/scripts/check/check.sh"
printf '%s\n' '#!/usr/bin/env bash' >"$repo/scripts/check/__tests__/check.test.sh"
printf '%s\n' 'bash auth-check.sh' >>"$repo/Makefile"
expect_fail "rule 4: a mention of auth-check.sh is not a caller of check.sh" "$repo" 'rule 4: scripts/check/check.sh has no caller'

repo=$(new_repo no-caller)
printf '%s\n' '#!/usr/bin/env bash' >"$repo/scripts/check/orphan.sh"
printf '%s\n' '#!/usr/bin/env bash' >"$repo/scripts/check/__tests__/orphan.test.sh"
expect_fail "rule 4: a script with no caller" "$repo" 'rule 4: scripts/check/orphan.sh has no caller'

repo=$(new_repo readme-only-caller)
printf '%s\n' '#!/usr/bin/env bash' >"$repo/scripts/check/orphan.sh"
printf '%s\n' '#!/usr/bin/env bash' >"$repo/scripts/check/__tests__/orphan.test.sh"
printf '%s\n' 'Checks the repo.' 'Run orphan.sh to check.' >"$repo/scripts/check/README.md"
expect_fail "rule 4: the folder's own README is not a caller" "$repo" 'rule 4: scripts/check/orphan.sh has no caller'

repo=$(new_repo sibling-caller)
printf '%s\n' '#!/usr/bin/env bash' 'bash helper.sh' >"$repo/scripts/check/good.sh"
printf '%s\n' '#!/usr/bin/env bash' >"$repo/scripts/check/helper.sh"
printf '%s\n' '#!/usr/bin/env bash' >"$repo/scripts/check/__tests__/helper.test.sh"
expect_pass "a sibling script is a caller" "$repo"

repo=$(new_repo project-checks)
mkdir -p "$repo/apps/demo/checks" "$repo/apps/demo/scripts/__tests__"
printf '%s\n' '#!/usr/bin/env bash' 'echo check' >"$repo/apps/demo/checks/one.sh"
expect_fail "a project checks folder needs a README" "$repo" 'rule 1: apps/demo/checks holds scripts but has no README.md'
printf '%s\n' 'The demo checks.' >"$repo/apps/demo/checks/README.md"
expect_pass "a project check needs no test and no caller" "$repo"

repo=$(new_repo project-scripts)
mkdir -p "$repo/apps/demo/scripts/__tests__"
printf '%s\n' 'Demo tooling.' >"$repo/apps/demo/scripts/README.md"
printf '%s\n' '#!/usr/bin/env bash' 'echo tool' >"$repo/apps/demo/scripts/tool.sh"
expect_fail "a project script needs a test" "$repo" 'rule 3: apps/demo/scripts/tool.sh has no test'
printf '%s\n' '#!/usr/bin/env bash' >"$repo/apps/demo/scripts/__tests__/tool.test.sh"
expect_fail "a project script needs a caller" "$repo" 'rule 4: apps/demo/scripts/tool.sh has no caller'
printf '%s\n' 'bash apps/demo/scripts/tool.sh' >"$repo/Makefile.demo"
expect_pass "a project script with a test and a caller" "$repo"

out=$(cd "$work" && bash "$script" 2>&1) && rc=0 || rc=$?
[ "$rc" = 2 ] || fail "outside a checkout: exit $rc, want 2: $out"
out=$(cd "$work/clean" && bash "$script" extra 2>&1) && rc=0 || rc=$?
[ "$rc" = 2 ] || fail "an argument: exit $rc, want 2: $out"

[ "$failures" = 0 ] || { echo "script-layout tests: $failures failed"; exit 1; }
echo "script-layout tests ok"
