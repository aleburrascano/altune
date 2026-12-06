#!/usr/bin/env bash
set -euo pipefail
usage="usage: check-setup.sh   run in CI from the checkout: install what the ci tier of scripts/check/run.sh needs (the go tools, the pinned shellcheck, the pinned SwiftLint, and the node dependencies of the root, apps/ios, apps/dashboard, packages/design-tokens and apps/web) side by side, then show each install's whole output in a fixed order; exits 1 when any install failed"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }
root=$(git rev-parse --show-toplevel)
cd "$root"

out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
names=()
pids=()

start() {
  local name=$1
  shift
  "$@" >"$out/$name.log" 2>&1 &
  names+=("$name")
  pids+=($!)
}

start go-tools bash scripts/runner/go-tools.sh
start shellcheck bash scripts/check/shellcheck-install.sh
start swiftlint bash scripts/check/swiftlint-install.sh
start root-deps bash -c 'corepack enable && pnpm install --frozen-lockfile'
start client-deps npm ci --prefix apps/ios
start dashboard-deps npm ci --prefix apps/dashboard
start tokens-deps npm ci --prefix packages/design-tokens
start web-deps npm ci --prefix apps/web

failed=0
for i in "${!names[@]}"; do
  rc=0
  wait "${pids[$i]}" || rc=$?
  echo "::group::${names[$i]} (exit $rc)"
  cat "$out/${names[$i]}.log"
  echo "::endgroup::"
  if [ "$rc" != 0 ]; then
    echo "check-setup: ${names[$i]} failed with exit $rc" >&2
    failed=1
  fi
done
exit "$failed"
