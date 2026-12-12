#!/usr/bin/env bash
export name="go-api no vague names, whole tree (lintnames)"
export tiers="push ci"
export inputs="apps/api scripts/check/go-tool.sh"
export needs="go"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bin=$(bash "$CHECK_ROOT/scripts/check/go-tool.sh" lintnames)
cd apps/api
"$bin" "$(git rev-list --max-parents=0 HEAD | tail -n 1)"
