#!/usr/bin/env bash
export name="go-api no vague names, whole tree (lintnames)"
export tiers="push ci"
export inputs="apps/api scripts/check/go-tool.sh"
export needs="go"
. "$(dirname "$0")/../lib.sh"
bin=$(bash scripts/check/go-tool.sh lintnames)
cd apps/api
"$bin" "$(git rev-list --max-parents=0 HEAD | tail -n 1)"
