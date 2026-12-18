#!/usr/bin/env bash
export name="go-api go.mod and go.sum are tidy, when a change affects any Go package"
export tiers="push ci"
export inputs="apps/api"
export narrowed="1"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/api
go_pin
packages=$(affected_go_packages)
[ -n "$packages" ] || exit 0
go mod tidy -diff
