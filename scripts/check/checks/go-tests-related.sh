#!/usr/bin/env bash
export name="go-api tests of the changed packages and their importers (CI's backend-tests job runs every package)"
export tiers="push"
export inputs="apps/api scripts/check/go-test-shard.sh scripts/check/go-test-timings"
export needs="go git"
export base_key="1"
. "$(dirname "$0")/../lib.sh"
go_pin
heavy bash scripts/check/go-test-shard.sh --related "$CHECK_BASE"
