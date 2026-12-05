#!/usr/bin/env bash
export name="go-api no sleeping to wait in a test: wait on the event, a condition or a synctest bubble (lintsleeps)"
export tiers="push ci"
export inputs="services/go-api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd services/go-api
go_pin
go run ./scripts/lintsleeps .
