#!/usr/bin/env bash
export name="SLO specs validate and follow the repo rules (slo-specs)"
export tiers="push ci"
export inputs="spec/slo spec/events spec/features scripts/spec/events.mjs scripts/check/slo-specs.sh scripts/check/slo-specs.mjs scripts/check/tools scripts/check/go-tool.sh"
export needs="go node"
export deps="."
. "$(dirname "$0")/../lib.sh"
bash scripts/check/slo-specs.sh
