#!/usr/bin/env bash
export name="go-api deadcode"
export tiers="ci"
export inputs="apps/api apps/api/scripts/deadcode.sh"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/api
go_pin
heavy bash "$CHECK_ROOT/apps/api/scripts/deadcode.sh"
