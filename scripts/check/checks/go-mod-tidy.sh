#!/usr/bin/env bash
export name="go-api go.mod and go.sum are tidy"
export tiers="push ci"
export inputs="apps/api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd apps/api
go_pin
go mod tidy -diff
