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
  flag backend '^(services/go-api/|scripts/ops/uptime/|services/supabase/|\.github/workflows/pr-checks\.yml|scripts/check/changes\.sh|scripts/runner/(checkout|cleanup|node-deps|postgres)\.sh|scripts/check/test-backend)'
  flag mobile '^(client/|services/go-api/(openapi\.json|internal/(shared/events/|search/internal/domain/events\.go))|\.github/workflows/pr-checks\.yml|scripts/check/(changes|client-mutate)\.sh|scripts/runner/(checkout|cleanup|node-deps|postgres)\.sh|scripts/check/test-mobile)'
  flag overseer '^(apps/dashboard/|services/go-api/internal/overseer/|services/go-api/cmd/overseer/|\.github/workflows/pr-checks\.yml|scripts/check/changes\.sh|scripts/runner/(checkout|cleanup|node-deps|postgres)\.sh)'
} | tee -a "${GITHUB_OUTPUT:-/dev/null}"
