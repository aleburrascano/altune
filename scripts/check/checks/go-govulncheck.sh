#!/usr/bin/env bash
export name="go-api govulncheck"
export tiers="ci"
export inputs="@daily services/go-api scripts/runner/go-tools.sh"
export needs="go govulncheck"
. "$(dirname "$0")/../lib.sh"
cd services/go-api
go_pin
heavy govulncheck ./...
