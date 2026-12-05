#!/usr/bin/env bash
export name="go-api spec breaks nothing the base promised (api-breaking-changes.sh)"
export tiers="push ci"
export inputs="services/go-api scripts/check/api-breaking-changes.sh"
export needs="go jq"
export base_key="1"
. "$(dirname "$0")/../lib.sh"
go_pin
bash scripts/check/api-breaking-changes.sh "$CHECK_BASE"
