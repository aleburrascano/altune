#!/usr/bin/env bash
export name="the API carries no layout fields the client would draw (client-dynamic-layout)"
export tiers="push ci"
export inputs="apps/api/openapi.json apps/expo/src/README.md scripts/check/client-dynamic-layout.sh"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/client-dynamic-layout.sh
