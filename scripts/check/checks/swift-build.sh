#!/usr/bin/env bash
export name="Swift: AltuneKit builds with no warnings and its tests pass (swift build, swift test)"
export tiers="push ci"
export inputs="apps/ios/AltuneKit packages/test-cases apps/api/openapi.json scripts/check/swift-checks.sh scripts/check/swift-app.pin"
export locks="swiftpm"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/swift-checks.sh build
