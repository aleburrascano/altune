#!/usr/bin/env bash
export name="go-api no sleeping to wait in a test: wait on the event, a condition or a synctest bubble (lintsleeps)"
export tiers="push ci"
export inputs="apps/api scripts/check/go-tool.sh"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
go_pin
bin=$(bash "$CHECK_ROOT/scripts/check/go-tool.sh" lintsleeps)
cd apps/api
"$bin" .
