#!/usr/bin/env bash
export name="go-api no comments, whole tree (lintcomments)"
export tiers="push ci"
export inputs="apps/api scripts/check/go-tool.sh"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
go_pin
bin=$(bash "$CHECK_ROOT/scripts/check/go-tool.sh" lintcomments)
cd apps/api
"$bin" --all .
