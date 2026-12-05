#!/usr/bin/env bash
export name="go-api module shape: root, door, layers, file map, setters, globals, names, README line 1, README size and names (lintdoors --shape)"
export tiers="push ci"
export inputs="apps/api"
export needs="go"
. "$(dirname "$0")/../lib.sh"
cd apps/api
go_pin
go run ./scripts/lintdoors --shape .
