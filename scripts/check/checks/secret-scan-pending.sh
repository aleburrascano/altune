#!/usr/bin/env bash
export name="secret scan (pending changes)"
export tiers="commit"
export needs="go jq"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/secret-scan.sh --pending
