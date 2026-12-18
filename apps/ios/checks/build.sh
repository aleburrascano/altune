#!/usr/bin/env bash
export name="Swift: AltuneKit builds with no warnings and its tests pass (swift build, swift test)"
export tiers="ci"
export inputs="apps/ios/AltuneKit spec/cases spec/events apps/api/openapi.json packages/icons/icons.json apps/ios/scripts/checks.sh apps/ios/scripts/app.pin"
export locks="swiftpm"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash "$CHECK_ROOT/apps/ios/scripts/checks.sh" build
