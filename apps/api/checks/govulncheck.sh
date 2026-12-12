#!/usr/bin/env bash
export name="go-api govulncheck"
export tiers="ci"
export inputs="@daily apps/api scripts/runner/go-tools.sh"
export needs="go govulncheck"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
go_pin
cd apps/api
heavy govulncheck ./...
