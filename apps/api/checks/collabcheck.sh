#!/usr/bin/env bash
export name="go-api collaborators, every package a change affects: no nil guard on a required one, no collaborator option (collabcheck, whole module on main)"
export tiers="ci"
export inputs="apps/api scripts/check/go-tool.sh"
export narrowed="1"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/api
go_pin
packages=$(affected_go_packages)
[ -n "$packages" ] || exit 0
! grep -qxF ./cmd/collabcheck <<<"$packages" || packages=./...
mapfile -t packages <<<"$packages"
bin=$(bash "$CHECK_ROOT/scripts/check/go-tool.sh" collabcheck)
go vet -vettool="$bin" "${packages[@]}"
