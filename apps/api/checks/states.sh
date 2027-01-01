#!/usr/bin/env bash
export name="go-api each module moves its state by a declared table of from, event, named guard and to (lintstates)"
export tiers="push ci"
export inputs="apps/api scripts/check/go-tool.sh"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
go_pin
bin=$(bash "$CHECK_ROOT/scripts/check/go-tool.sh" lintstates)
cd apps/api
"$bin" .
