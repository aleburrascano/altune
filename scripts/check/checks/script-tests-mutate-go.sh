#!/usr/bin/env bash
export name="go-mutate.sh self-test"
export tiers="ci"
export inputs="scripts/check/go-mutate.sh scripts/check/__tests__/go-mutate.test.sh apps/api/go.mod apps/api/go.sum"
export needs="go jq"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/__tests__/go-mutate.test.sh
