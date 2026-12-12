#!/usr/bin/env bash
export name="check-ownership: each test suite runs in exactly one CI job (pr-ci-dupes)"
export tiers="push ci"
export inputs=".github .gitea scripts apps packages"
export needs="node"
export deps="."
. "$(dirname "$0")/../lib.sh"
node scripts/check/pr-ci-dupes.mjs
