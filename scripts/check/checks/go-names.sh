#!/usr/bin/env bash
export name="go-api no vague names, whole tree (lintnames)"
export tiers="push ci"
export inputs="@head services/go-api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd services/go-api
go_pin
go run ./scripts/lintnames "$(git rev-list --max-parents=0 HEAD | tail -n 1)"
