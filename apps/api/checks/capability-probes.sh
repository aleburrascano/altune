#!/usr/bin/env bash
export name="go-api no type assertion probes for an optional capability"
export tiers="push ci"
export inputs="apps/api apps/api/scripts/capability-probes.sh"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash "$CHECK_ROOT/apps/api/scripts/capability-probes.sh"
