#!/usr/bin/env bash
export name="go-api no type assertion probes for an optional capability"
export tiers="push ci"
export inputs="services/go-api scripts/check/capability-probes.sh"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/capability-probes.sh
