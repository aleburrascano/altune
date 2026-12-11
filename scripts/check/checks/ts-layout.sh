#!/usr/bin/env bash
export name="TS client file layout: no 3 files in a folder share a name prefix (ts-layout)"
export tiers="commit push ci"
export inputs="apps/web apps/expo apps/dashboard packages scripts/check/ts-layout.mjs"
export needs="node"
. "$(dirname "$0")/../lib.sh"
node scripts/check/ts-layout.mjs
