#!/usr/bin/env bash
export name="go-api spec: every operation declares 503 and every numeric query parameter its minimum and maximum (contract.sh)"
export tiers="push ci"
export inputs="apps/api/openapi.json apps/api/scripts/contract.sh"
export needs="jq"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash "$CHECK_ROOT/apps/api/scripts/contract.sh"
