#!/usr/bin/env bash
export name="go-api every ruleguard rule flags its probe and passes its near miss (ruleguard-selftest)"
export tiers="ci"
export inputs="apps/api apps/api/scripts/ruleguard-selftest.sh scripts/runner/golangci-cache.sh"
export needs="go golangci-lint"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
go_pin
heavy bash "$CHECK_ROOT/apps/api/scripts/ruleguard-selftest.sh"
