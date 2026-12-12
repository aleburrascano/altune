#!/usr/bin/env bash
export name="applied migrations are append-only (migrations-append-only)"
export tiers="push ci"
export inputs="apps/api/migrations apps/api/scripts/migrations-append-only.sh"
export base_key="1"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash "$CHECK_ROOT/apps/api/scripts/migrations-append-only.sh" "$CHECK_BASE" apps/api/migrations
