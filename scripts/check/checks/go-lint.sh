#!/usr/bin/env bash
export name="go-api strict linters, whole module, every linter as CI runs them"
export tiers="ci"
export inputs="services/go-api scripts/runner/golangci-cache.sh"
export needs="go golangci-lint"
. "$(dirname "$0")/../lib.sh"
cache=$(lint_cache)
cd services/go-api
go_pin
heavy env GOLANGCI_LINT_CACHE="$cache" golangci-lint run --config .golangci.strict.yml --allow-serial-runners ./...
