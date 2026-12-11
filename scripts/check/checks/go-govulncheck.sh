#!/usr/bin/env bash
export name="go-api and check-tools govulncheck"
export tiers="ci"
export inputs="@daily apps/api scripts/check/tools scripts/runner/go-tools.sh"
export needs="go govulncheck"
. "$(dirname "$0")/../lib.sh"
go_pin
(cd apps/api && heavy govulncheck ./...)
cd scripts/check/tools
mapfile -t tool_packages < <(go list tool)
heavy govulncheck "${tool_packages[@]}"
