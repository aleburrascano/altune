#!/usr/bin/env bash
set -euo pipefail
if [ -n "${1:-}" ] && base=$(git merge-base "$1" HEAD 2>/dev/null); then
  changed=$(git diff --name-only "$base" HEAD)
else
  changed=all
fi
flag() {
  if [ "$changed" = all ] || grep -qE "$2" <<<"$changed"; then echo "$1=true"; else echo "$1=false"; fi
}
{
  flag backend '^(apps/api/|scripts/ops/uptime/|\.github/workflows/pr-checks\.yml|scripts/check/changes\.sh|scripts/runner/(checkout|cleanup|node-deps|postgres)\.sh|scripts/check/test-backend)'
  flag mobile '^(apps/expo/|apps/api/(openapi\.json|shared/events/|search/internal/domain/events\.go)|\.github/workflows/pr-checks\.yml|scripts/check/(changes|client-mutate)\.sh|scripts/runner/(checkout|cleanup|node-deps|postgres)\.sh|scripts/check/test-mobile)'
  flag overseer '^(apps/dashboard/|apps/api/overseer/|apps/api/cmd/overseer/|\.github/workflows/pr-checks\.yml|scripts/check/changes\.sh|scripts/runner/(checkout|cleanup|node-deps|postgres)\.sh)'
  flag ios '^(apps/ios/|packages/design-tokens/|packages/icons/|packages/strings/|spec/cases/|apps/api/openapi\.json|\.github/workflows/pr-checks\.yml|scripts/check/(changes|xcodebuild-ios)\.sh|scripts/check/swift-app\.pin)'
} | tee -a "${GITHUB_OUTPUT:-/dev/null}"
