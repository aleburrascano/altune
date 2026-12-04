#!/usr/bin/env bash
export name="secret scan (commits since base)"
export tiers="push ci"
export inputs="@head scripts/check"
export needs="go jq"
export base_key="1"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/secret-scan.sh "$CHECK_BASE"
