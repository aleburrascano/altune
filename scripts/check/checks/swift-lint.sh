#!/usr/bin/env bash
export name="Swift: every file of the app passes SwiftLint --strict"
export tiers="push ci"
export inputs="apps/ios-swift scripts/check/swift-checks.sh scripts/check/swift-app.pin scripts/check/swiftlint.pin"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/swift-checks.sh lint
