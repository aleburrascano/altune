#!/usr/bin/env bash
export name="go-api acquisition selection gate"
export tiers="ci"
export inputs="apps/api"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/api
go_pin
heavy go run ./cmd/acquisitioneval -baseline ./cmd/acquisitioneval/baselines.json
