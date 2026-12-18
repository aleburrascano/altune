#!/usr/bin/env bash
export name="go-api strict linters, every package a change affects, every linter as CI runs them (whole module on main)"
export tiers="ci"
export inputs="apps/api scripts/runner/golangci-cache.sh scripts/runner/go-tools.sh scripts/runner/require-golangci.sh"
export narrowed="1"
export needs="go golangci-lint"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cache=$(lint_cache)
cd apps/api
go_pin
packages=$(affected_go_packages)
[ -n "$packages" ] || exit 0
mapfile -t packages <<<"$packages"
bash "$CHECK_ROOT/scripts/runner/require-golangci.sh"
heavy env GOLANGCI_LINT_CACHE="$cache" golangci-lint run --config .golangci.strict.yml --allow-serial-runners "${packages[@]}"
