#!/usr/bin/env bash
set -euo pipefail

cd "${CHECK_ROOT:?lib.sh is sourced by a check that run.sh started}"

heavy() {
  if [ -f "$HOME/.claude/bin/heavy.sh" ]; then
    bash "$HOME/.claude/bin/heavy.sh" "$@"
  else
    "$@"
  fi
}

pinned() {
  bash "$CHECK_ROOT/scripts/check/mise-run.sh" "$@"
}

go_pin() {
  local module=${1:-${CHECK_PROJECT:-}} go_version
  [ -n "$module" ] || { echo "go_pin: name the Go module folder, as a check outside a project's checks/ folder must" >&2; exit 2; }
  go_version=$(awk '/^go /{print $2; exit}' "$CHECK_ROOT/$module/go.mod")
  export GOTOOLCHAIN="go$go_version"
}

lint_cache() {
  bash "$CHECK_ROOT/scripts/runner/golangci-cache.sh" "$CHECK_ROOT"
}

run_tests() {
  local test start
  for test in "$@"; do
    [ -f "$test" ] || continue
    start=$SECONDS
    bash "$test" || { echo "== $test FAILED"; return 1; }
    echo "== $test ($((SECONDS - start))s)"
  done
}

run_tests_parallel() {
  local out test count=0 rc=0 n limit=${CHECK_TEST_JOBS:-$(nproc 2>/dev/null || echo 1)} names=()
  out=$(mktemp -d)
  for test in "$@"; do
    [ -f "$test" ] || continue
    count=$((count + 1))
    names[count]=$test
    while [ "$(jobs -rp | wc -l)" -ge "$limit" ]; do wait -n || true; done
    (
      start=$SECONDS
      status=0
      bash "$test" >"$out/$count.log" 2>&1 || status=$?
      echo "$status" >"$out/$count.rc"
      echo "$((SECONDS - start))" >"$out/$count.s"
    ) &
  done
  wait
  for ((n = 1; n <= count; n++)); do
    if [ "$(cat "$out/$n.rc")" = 0 ]; then
      echo "== ${names[n]} ($(cat "$out/$n.s")s)"
    else
      echo "== ${names[n]} FAILED ($(cat "$out/$n.s")s)"
      cat "$out/$n.log"
      rc=1
    fi
  done
  rm -rf "$out"
  return "$rc"
}

affected_go_packages() {
  local module packages
  if [ "${CHECK_AFFECTED_SINCE:-all}" = all ]; then
    echo "selected: all Go packages: ${CHECK_AFFECTED_WHY:-no base to compare with}" >&2
    echo ./...
    return 0
  fi
  module=$(cd "$CHECK_ROOT/apps/api" && go list -m) || return 1
  packages=$(bash "$CHECK_ROOT/apps/api/scripts/affected-packages.sh" "$CHECK_AFFECTED_SINCE") || return 1
  awk -v skip="${#module}" '$0 != "" { print "." substr($0, skip + 1) }' <<<"$packages"
}

changed_files() {
  git -c core.quotePath=false diff --name-only --diff-filter=ACMR "$CHECK_BASE" -- "$@"
}
