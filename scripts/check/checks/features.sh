#!/usr/bin/env bash
export name="feature files are well formed and the catalog tests pass (features)"
export tiers="push ci"
export inputs="spec/features spec/catalog.config.json scripts/catalog scripts/spec/events.mjs scripts/spec/iosEvents.mjs scripts/spec/iosScreens.mjs"
export needs="node"
export deps="."
. "$(dirname "$0")/../lib.sh"
bash scripts/catalog/__tests__/catalog.test.sh
node scripts/catalog/cli.mjs --validate spec/features
