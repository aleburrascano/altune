#!/usr/bin/env bash
export name="client feature folders are backend module names or device-only (feature-names)"
export tiers="push ci"
export inputs="client/src/features services/go-api/internal scripts/check/feature-names.sh"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/feature-names.sh
