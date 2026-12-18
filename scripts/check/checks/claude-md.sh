#!/usr/bin/env bash
export name="the root CLAUDE.md has at most 15 lines, and each app and module CLAUDE.md is exactly @README.md (claude-md)"
export tiers="commit push ci"
export inputs="."
export needs="node"
. "$(dirname "$0")/../lib.sh"
node scripts/check/claude-md.mjs
