#!/usr/bin/env bash
export name="go-api tests of the changed packages and their importers (CI's backend-tests job runs every package on main)"
export tiers="push"
export inputs="apps/api spec docs/features docs/providers/schema apps/dashboard/src/test/fixtures"
export needs="go git"
export base_key="1"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
go_pin
heavy bash "$CHECK_ROOT/apps/api/scripts/test-shard.sh" --related "$CHECK_BASE"
