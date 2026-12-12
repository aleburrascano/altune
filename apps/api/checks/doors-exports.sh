#!/usr/bin/env bash
export name="go-api module doors and imports: a module imports only itself and shared, nothing outside a module imports its inner packages, test support only from tests, no unused root export (lintdoors --exports)"
export tiers="push ci"
export inputs="apps/api scripts/check/go-tool.sh"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
go_pin
bin=$(bash "$CHECK_ROOT/scripts/check/go-tool.sh" lintdoors)
cd apps/api
"$bin" --exports .
