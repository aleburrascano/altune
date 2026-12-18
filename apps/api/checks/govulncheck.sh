#!/usr/bin/env bash
export name="go-api govulncheck, every package a change affects (whole module on main)"
export tiers="ci"
export inputs="@daily apps/api scripts/runner/go-tools.sh"
export narrowed="1"
export needs="go govulncheck"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
go_pin
cd apps/api
packages=$(affected_go_packages)
[ -n "$packages" ] || exit 0
mapfile -t packages <<<"$packages"
heavy govulncheck "${packages[@]}"
