#!/usr/bin/env bash
export name="go-api migration numbers are unique"
export tiers="push ci"
export inputs="apps/api/migrations scripts/check/migration-prefixes.sh"
export base_key="1"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/migration-prefixes.sh apps/api/migrations "$CHECK_BASE_REF"
