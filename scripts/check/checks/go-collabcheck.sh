#!/usr/bin/env bash
export name="go-api collaborators: no nil guard on a required one, no collaborator option (collabcheck)"
export tiers="ci"
export inputs="apps/api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd apps/api
go_pin
go run ./cmd/collabcheck ./...
