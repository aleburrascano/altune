#!/usr/bin/env bash
export name="web feature folders are backend module names or device-only (feature-names)"
export tiers="push ci"
export inputs="apps/web/src/features apps/api scripts/check/feature-names.sh"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/feature-names.sh apps/web/src/features
