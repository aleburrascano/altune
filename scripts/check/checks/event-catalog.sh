#!/usr/bin/env bash
export name="web and iOS send what the event catalog says, and the shared cases show every live event (event-catalog)"
export tiers="push ci"
export inputs="spec/events spec/cases/telemetry apps/web/src apps/ios/Altune apps/ios/AltuneKit/Sources scripts/check/event-catalog.mjs scripts/spec/events.mjs scripts/spec/iosEvents.mjs"
export needs="node"
export deps="."
. "$(dirname "$0")/../lib.sh"
node scripts/check/event-catalog.mjs
