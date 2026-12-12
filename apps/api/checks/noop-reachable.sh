#!/usr/bin/env bash
export name="go-api every Noop constructor is used by production code"
export tiers="push ci"
export inputs="apps/api apps/api/scripts/noop-reachable.sh"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash "$CHECK_ROOT/apps/api/scripts/noop-reachable.sh"
