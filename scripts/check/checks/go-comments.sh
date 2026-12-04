#!/usr/bin/env bash
export name="go-api no comments, whole tree (lintcomments)"
export tiers="push ci"
export inputs="services/go-api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd services/go-api
go_pin
go run ./scripts/lintcomments --all .
