#!/usr/bin/env bash
export name="go-api module doors and imports: a module imports only itself and shared, nothing outside a module imports its inner packages, test support only from tests, no unused root export (lintdoors --exports)"
export tiers="push ci"
export inputs="apps/api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd apps/api
go_pin
go run ./scripts/lintdoors --exports .
