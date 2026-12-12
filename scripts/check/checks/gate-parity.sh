#!/usr/bin/env bash
export name="gate parity with main"
export tiers="push ci"
export inputs=".github .gitea scripts apps packages"
export needs="node"
export deps="."
. "$(dirname "$0")/../lib.sh"
node scripts/check/gate-parity.mjs
