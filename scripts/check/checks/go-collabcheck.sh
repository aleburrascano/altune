#!/usr/bin/env bash
export name="go-api collaborators: no nil guard on a required one, no collaborator option (collabcheck)"
export tiers="ci"
export inputs="services/go-api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd services/go-api
go_pin
go run ./cmd/collabcheck ./...
