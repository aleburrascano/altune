#!/usr/bin/env bash
export name="the iOS app names every screen the catalog lists on ios, and no other (screens)"
export tiers="push ci"
export inputs="spec/events apps/ios/Altune scripts/check/screens.mjs scripts/spec/events.mjs scripts/spec/iosEvents.mjs scripts/spec/iosScreens.mjs"
export needs="node"
export deps="."
. "$(dirname "$0")/../lib.sh"
node scripts/check/screens.mjs
