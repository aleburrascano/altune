#!/usr/bin/env bash
export name="go-api vet, whole module, so an importer a change broke fails here"
export tiers="push ci"
export inputs="apps/api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd apps/api
go_pin
heavy go vet ./...
