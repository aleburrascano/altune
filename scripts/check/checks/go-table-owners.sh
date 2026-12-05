#!/usr/bin/env bash
export name="go-api table owners: only the module whose adapters/persistence repo files write a table writes it, every written table has one owner (lintarch)"
export tiers="push ci"
export inputs="services/go-api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd services/go-api
go_pin
go run ./scripts/lintarch .
