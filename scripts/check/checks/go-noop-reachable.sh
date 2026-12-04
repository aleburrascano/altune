#!/usr/bin/env bash
export name="go-api every Noop constructor is used by production code"
export tiers="push ci"
export inputs="services/go-api scripts/check/noop-reachable.sh"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/noop-reachable.sh
