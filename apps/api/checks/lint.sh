#!/usr/bin/env bash
export name="go-api strict linters, whole module, every linter as CI runs them"
export tiers="ci"
export inputs="apps/api scripts/runner/golangci-cache.sh scripts/runner/go-tools.sh scripts/runner/require-golangci.sh"
export needs="go golangci-lint"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cache=$(lint_cache)
cd apps/api
go_pin
bash "$CHECK_ROOT/scripts/runner/require-golangci.sh"
heavy env GOLANGCI_LINT_CACHE="$cache" golangci-lint run --config .golangci.strict.yml --allow-serial-runners ./...
