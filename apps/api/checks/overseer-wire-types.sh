#!/usr/bin/env bash
export name="overseer wire types match the go-api spec (genoverseertypes --check)"
export tiers="commit push ci"
export inputs="apps/api scripts/check/go-tool.sh"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
go_pin
bin=$(bash "$CHECK_ROOT/scripts/check/go-tool.sh" genoverseertypes)
cd apps/api
"$bin" --check openapi.json overseer/internal/adapters/goapi/wire.generated.go
