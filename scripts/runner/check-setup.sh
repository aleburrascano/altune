#!/usr/bin/env bash
set -euo pipefail
usage="usage: check-setup.sh   run in CI from the checkout: install what the ci tier of scripts/check/run.sh needs (the go tools, the pinned shellcheck, the pinned SwiftLint, and the node dependencies of the root, apps/expo, apps/dashboard, packages/design-tokens and apps/web) side by side, then show each install's whole output in a fixed order; exits 1 when any install failed"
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

reqs=
if [ -n "${CHECK_SHARD:-}" ] && [ -f scripts/check/run.sh ]; then
  reqs=$(bash scripts/check/run.sh ci --shard "$CHECK_SHARD" --list-requirements) || reqs=
fi

wants() {
  [ -z "$reqs" ] && return 0
  local item
  for item in "$@"; do
    grep -qxF "$item" <<<"$reqs" && return 0
  done
  return 1
}

wants needs:golangci-lint needs:govulncheck check:apps/api/script-tests check:script-tests-check && start go-tools bash scripts/runner/go-tools.sh
wants check:shellcheck check:script-tests-check && start shellcheck bash scripts/check/shellcheck-install.sh
wants check:apps/ios/lint check:script-tests-check && start swiftlint bash apps/ios/scripts/swiftlint-install.sh
wants deps:. && start root-deps bash -c 'corepack enable && pnpm install --frozen-lockfile'
wants deps:apps/expo && start client-deps npm ci --prefix apps/expo --prefer-offline --no-audit --no-fund
wants deps:apps/dashboard && start dashboard-deps npm ci --prefix apps/dashboard --prefer-offline --no-audit --no-fund
wants deps:packages/design-tokens && start tokens-deps npm ci --prefix packages/design-tokens --prefer-offline --no-audit --no-fund
wants deps:apps/web && start web-deps npm ci --prefix apps/web --prefer-offline --no-audit --no-fund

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
