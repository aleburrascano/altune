#!/usr/bin/env bash
export name="check-tools govulncheck"
export tiers="ci"
export inputs="@daily scripts/check/tools scripts/runner/go-tools.sh"
export needs="go govulncheck"
. "$(dirname "$0")/../lib.sh"
go_pin apps/api
cd scripts/check/tools
tool_list=$(go list tool)
mapfile -t tool_packages <<<"$tool_list"
heavy govulncheck "${tool_packages[@]}"
