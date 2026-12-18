#!/usr/bin/env bash
export name="a pull request runs only what it affects, and main runs everything (affected-only)"
export tiers="push ci"
export inputs=".github scripts apps packages"
export needs="node"
export deps="."
. "$(dirname "$0")/../lib.sh"
node scripts/check/affected-only.mjs
