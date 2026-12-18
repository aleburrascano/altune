#!/usr/bin/env bash
export name="web gates each catch a planted break"
export tiers="ci"
export inputs="apps/web apps/api/openapi.json"
export whole="each gate scans the whole app before and after its planted break"
export needs="node"
export deps="apps/web"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/web
heavy npm run --silent prove
