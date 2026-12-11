#!/usr/bin/env bash
export name="web production build"
export tiers="ci"
export inputs="apps/web packages/design-tokens/fonts"
export needs="npx"
export deps="apps/web"
. "$(dirname "$0")/../lib.sh"
cd apps/web
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
heavy npx vite build --outDir "$out" --emptyOutDir >/dev/null
