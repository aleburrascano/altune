#!/usr/bin/env bash
export name="go-api table owners: only the module whose adapters/persistence repo files write a table writes it, every written table has one owner (lintarch)"
export tiers="push ci"
export inputs="apps/api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd apps/api
go_pin
go run ./scripts/lintarch .
