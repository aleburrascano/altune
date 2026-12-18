#!/usr/bin/env bash
export name="go-api spec breaks nothing the base promised (breaking-changes.sh)"
export tiers="push ci"
export inputs="apps/api apps/api/scripts/breaking-changes.sh"
export whole="it compares one file with the base, and stops at once when that file is the same"
export needs="go jq"
export base_key="1"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
go_pin
bash "$CHECK_ROOT/apps/api/scripts/breaking-changes.sh" "$CHECK_BASE"
