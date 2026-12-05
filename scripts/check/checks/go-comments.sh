#!/usr/bin/env bash
export name="go-api no comments, whole tree (lintcomments)"
export tiers="push ci"
export inputs="apps/api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd apps/api
go_pin
go run ./scripts/lintcomments --all .
