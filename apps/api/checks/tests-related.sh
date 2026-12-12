#!/usr/bin/env bash
export name="go-api tests of the changed packages and their importers (CI's backend-tests job runs every package)"
export tiers="push"
export inputs="apps/api apps/api/scripts/test-shard.sh apps/api/scripts/test-timings"
export needs="go git"
export base_key="1"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
go_pin
heavy bash "$CHECK_ROOT/apps/api/scripts/test-shard.sh" --related "$CHECK_BASE"
