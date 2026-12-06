#!/usr/bin/env bash
export name="client-mutate.sh self-test"
export tiers="ci"
export inputs="scripts/check apps/ios"
export needs="node jq"
export deps="apps/ios"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/__tests__/client-mutate.test.sh
