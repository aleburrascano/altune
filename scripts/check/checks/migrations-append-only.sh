#!/usr/bin/env bash
export name="applied migrations are append-only (migrations-append-only)"
export tiers="push ci"
export inputs="apps/api/migrations scripts/check/migrations-append-only.sh"
export base_key="1"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/migrations-append-only.sh "$CHECK_BASE" apps/api/migrations
