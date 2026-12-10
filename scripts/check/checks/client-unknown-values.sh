#!/usr/bin/env bash
export name="every spec enum the client decodes has an unknown-value test (client-unknown-values)"
export tiers="push ci"
export inputs="apps/api/openapi.json apps/expo/src scripts/check/client-unknown-values.sh"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/client-unknown-values.sh
