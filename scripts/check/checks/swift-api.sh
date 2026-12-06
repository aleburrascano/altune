#!/usr/bin/env bash
export name="Swift: the generated API client follows apps/api/openapi.json (spec link, filtered paths, plugin output)"
export tiers="push ci"
export inputs="apps/ios-swift/AltuneKit/Sources/AltuneAPI apps/ios-swift/AltuneKit/Package.swift apps/api/openapi.json scripts/check/swift-checks.sh scripts/check/swift-app.pin"
export locks="swiftpm"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/swift-checks.sh api
