#!/usr/bin/env bash
export name="go-api table owners: only the module whose adapters/persistence repo files write a table writes it, every written table has one owner (lintarch)"
export tiers="push ci"
export inputs="apps/api scripts/check/go-tool.sh"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
go_pin
bin=$(bash "$CHECK_ROOT/scripts/check/go-tool.sh" lintarch)
cd apps/api
"$bin" .
