#!/usr/bin/env bash
export name="the root and each app have a CLAUDE.md of at most 15 lines, and each module CLAUDE.md is exactly @README.md (claude-md)"
export tiers="commit push ci"
export inputs="."
export needs="node"
. "$(dirname "$0")/../lib.sh"
node scripts/check/claude-md.mjs
