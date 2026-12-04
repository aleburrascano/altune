#!/usr/bin/env bash
export name="go-api module doors and imports: a module imports only itself and shared, nothing outside a module imports its inner packages, test support only from tests, no unused root export (lintdoors --exports)"
export tiers="push ci"
export inputs="services/go-api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd services/go-api
go_pin
go run ./scripts/lintdoors --exports .
