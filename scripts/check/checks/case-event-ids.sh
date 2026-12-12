#!/usr/bin/env bash
export name="every eventId in spec/cases is unique (case-event-ids)"
export tiers="push ci"
export inputs="spec/cases scripts/check/case-event-ids.mjs scripts/check/__tests__/case-event-ids.test.sh"
export needs="node"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/__tests__/case-event-ids.test.sh
node scripts/check/case-event-ids.mjs
