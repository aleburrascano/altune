#!/usr/bin/env bash
export name="go-api acquisition selection gate"
export tiers="ci"
export inputs="services/go-api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd services/go-api
go_pin
heavy go run ./cmd/acquisitioneval -baseline ./cmd/acquisitioneval/baselines.json
