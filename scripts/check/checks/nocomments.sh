#!/usr/bin/env bash
export name="no comments (whole tree)"
export tiers="push ci"
export inputs="."
export needs="go"
. "$(dirname "$0")/../lib.sh"
bin=$(bash scripts/check/go-tool.sh nocomments)
cd apps/api
"$bin" check ../..
