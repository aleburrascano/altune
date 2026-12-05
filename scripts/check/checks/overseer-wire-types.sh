#!/usr/bin/env bash
export name="overseer wire types match the go-api spec (genoverseertypes --check)"
export tiers="push ci"
export inputs="apps/api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd apps/api
go_pin
go run ./scripts/genoverseertypes --check openapi.json overseer/internal/adapters/goapi/wire.generated.go
