#!/usr/bin/env bash
export name="web biome check (format, imports, lint)"
export tiers="push ci"
export inputs="apps/web biome.json mise.toml scripts/check/mise-run.sh"
. "$(dirname "$0")/../lib.sh"
pinned biome check apps/web
