#!/usr/bin/env bash
export name="overseer wire types match the go-api spec (genoverseertypes --check)"
export tiers="push ci"
export inputs="services/go-api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd services/go-api
go_pin
go run ./scripts/genoverseertypes --check openapi.json internal/overseer/internal/adapters/goapi/wire.generated.go
