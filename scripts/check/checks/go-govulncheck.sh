#!/usr/bin/env bash
export name="go-api govulncheck"
export tiers="ci"
export inputs="@daily apps/api scripts/runner/go-tools.sh"
export needs="go govulncheck"
. "$(dirname "$0")/../lib.sh"
cd apps/api
go_pin
heavy govulncheck ./...
