#!/usr/bin/env bash
export name="go-api migration numbers are unique"
export tiers="push ci"
export inputs="apps/api/migrations apps/api/scripts/migration-prefixes.sh"
export base_key="1"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash "$CHECK_ROOT/apps/api/scripts/migration-prefixes.sh" apps/api/migrations "$CHECK_BASE_REF"
