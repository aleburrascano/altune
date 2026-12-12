#!/usr/bin/env bash
export name="user actions in the feature files name a screen and a catalog event (actions)"
export tiers="push ci"
export inputs="spec/features spec/events scripts/check/actions.mjs scripts/check/__tests__/actions.test.sh scripts/spec/events.mjs"
export needs="node"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/__tests__/actions.test.sh
node scripts/check/actions.mjs
