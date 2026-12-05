#!/usr/bin/env bash
export name="dashboard typecheck, lint, test and bundle budget"
export tiers="push ci"
export inputs="apps/dashboard"
export needs="npm"
export deps="apps/dashboard"
. "$(dirname "$0")/../lib.sh"
cd apps/dashboard
heavy npm run --silent typecheck
heavy npm run --silent lint
heavy npm run --silent test
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
heavy npx vite build --outDir "$out" --emptyOutDir >/dev/null
node scripts/size.mjs "$out"
