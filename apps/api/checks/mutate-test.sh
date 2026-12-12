#!/usr/bin/env bash
export name="mutate.sh self-test"
export tiers="ci"
export inputs="apps/api/scripts/mutate.sh apps/api/scripts/__tests__/mutate.test.sh apps/api/go.mod apps/api/go.sum"
export needs="go jq"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash "$CHECK_ROOT/apps/api/scripts/__tests__/mutate.test.sh"
