#!/usr/bin/env bash
export name="go-api deadcode"
export tiers="push ci"
export inputs="apps/api scripts/check/go-deadcode.sh scripts/check/go-tool.sh"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd apps/api
go_pin
heavy bash "$CHECK_ROOT/scripts/check/go-deadcode.sh"
