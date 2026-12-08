#!/usr/bin/env bash
export name="go-api spec: every operation declares 503 and every numeric query parameter its minimum and maximum (api-contract.sh)"
export tiers="push ci"
export inputs="apps/api/openapi.json scripts/check/api-contract.sh"
export needs="jq"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/api-contract.sh
