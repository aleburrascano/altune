#!/usr/bin/env bash
export name="the wire usage tool fails on each broken rule (wire-usage self-test)"
export tiers="ci"
export inputs="scripts/wire"
export needs="node"
export deps="apps/web apps/expo"
. "$(dirname "$0")/../lib.sh"
bash scripts/wire/__tests__/usage.test.sh
