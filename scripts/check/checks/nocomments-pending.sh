#!/usr/bin/env bash
export name="no comments (pending changes)"
export tiers="commit"
export needs="go"
. "$(dirname "$0")/../lib.sh"
bin=$(bash scripts/check/go-tool.sh nocomments)
cd services/go-api
"$bin" diff "$CHECK_BASE"
