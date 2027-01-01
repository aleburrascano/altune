#!/usr/bin/env bash
export name="go-api module diagrams are fresh: each module's diagrams.md matches its code (diagrams --check)"
export tiers="push ci"
export inputs="apps/api scripts/check/go-tool.sh"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
go_pin
bin=$(bash "$CHECK_ROOT/scripts/check/go-tool.sh" diagrams)
cd apps/api
"$bin" --check .
