#!/usr/bin/env bash
export name="go-api no inline duration literals: name each as a const or take it from config (lintdurations)"
export tiers="push ci"
export inputs="apps/api scripts/check/go-tool.sh"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
go_pin
bin=$(bash "$CHECK_ROOT/scripts/check/go-tool.sh" lintdurations)
cd apps/api
"$bin" .
