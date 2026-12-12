#!/usr/bin/env bash
export name="go-api file layout: a method lives in its type's file, no 3 files share a name prefix (lintlayout)"
export tiers="push ci"
export inputs="apps/api"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/api
go_pin
go run ./scripts/lintlayout .
