#!/usr/bin/env bash
export name="go-api collaborators: no nil guard on a required one, no collaborator option (collabcheck)"
export tiers="ci"
export inputs="apps/api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
bin=$(bash scripts/check/go-tool.sh collabcheck)
cd apps/api
go_pin
go vet -vettool="$bin" ./...
