#!/usr/bin/env bash
export name="go-api deadcode"
export tiers="push ci"
export inputs="services/go-api scripts/check/go-deadcode.sh"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd services/go-api
go_pin
heavy bash "$CHECK_ROOT/scripts/check/go-deadcode.sh"
