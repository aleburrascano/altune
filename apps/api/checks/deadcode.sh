#!/usr/bin/env bash
export name="go-api deadcode, the whole program, when a change affects any Go package"
export tiers="ci"
export inputs="apps/api apps/api/scripts/deadcode.sh"
export narrowed="1"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/api
go_pin
packages=$(affected_go_packages)
[ -n "$packages" ] || exit 0
heavy bash "$CHECK_ROOT/apps/api/scripts/deadcode.sh"
