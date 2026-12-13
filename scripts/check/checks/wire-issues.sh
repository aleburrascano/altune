#!/usr/bin/env bash
export name="every wire-usage pending or retire entry names an open issue (wire-issues)"
export tiers="ci"
export inputs=""
export needs="jq"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/wire-issues.sh
