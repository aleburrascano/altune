#!/usr/bin/env bash
export name="go-api every ruleguard rule flags its probe and passes its near miss (ruleguard-selftest)"
export tiers="push ci"
export inputs="services/go-api scripts/check/ruleguard-selftest.sh scripts/runner/golangci-cache.sh"
export needs="go golangci-lint"
. "$(dirname "$0")/../lib.sh"
go_pin
heavy bash scripts/check/ruleguard-selftest.sh
