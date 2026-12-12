#!/usr/bin/env bash
export name="go-api vet, whole module, so an importer a change broke fails here"
export tiers="ci"
export inputs="apps/api"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/api
go_pin
heavy go vet ./...
