#!/usr/bin/env bash
export name="go-api handlers read request numbers through httpserver.QueryInt, never strconv (lintqueryparse)"
export tiers="push ci"
export inputs="apps/api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd apps/api
go_pin
go run ./scripts/lintqueryparse .
