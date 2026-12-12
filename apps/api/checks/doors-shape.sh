#!/usr/bin/env bash
export name="go-api module shape: root, door, layers, file map, setters, globals, names, README line 1, README size and names (lintdoors --shape)"
export tiers="commit push ci"
export inputs="apps/api scripts/check/go-tool.sh"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
go_pin
bin=$(bash "$CHECK_ROOT/scripts/check/go-tool.sh" lintdoors)
cd apps/api
"$bin" --shape .
