#!/usr/bin/env bash
export name="go-api no inline duration literals: name each as a const or take it from config (lintdurations)"
export tiers="push ci"
export inputs="services/go-api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd services/go-api
go_pin
go run ./scripts/lintdurations internal
