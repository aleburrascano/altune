#!/usr/bin/env bash
export name="go-api vet, every package a change affects, so an importer it broke fails here (whole module on main)"
export tiers="ci"
export inputs="apps/api"
export narrowed="1"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/api
go_pin
packages=$(affected_go_packages)
[ -n "$packages" ] || exit 0
mapfile -t packages <<<"$packages"
heavy go vet "${packages[@]}"
