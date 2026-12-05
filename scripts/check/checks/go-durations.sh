#!/usr/bin/env bash
export name="go-api no inline duration literals: name each as a const or take it from config (lintdurations)"
export tiers="push ci"
export inputs="apps/api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd apps/api
go_pin
go run ./scripts/lintdurations internal
