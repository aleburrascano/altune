#!/usr/bin/env bash
export name="every repo path named in a tracked markdown file exists in the tree (doc-paths-exist)"
export tiers="commit push ci"
export inputs="."
export needs="node"
. "$(dirname "$0")/../lib.sh"
node scripts/check/doc-paths-exist.mjs
