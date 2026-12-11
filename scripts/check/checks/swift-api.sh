#!/usr/bin/env bash
export name="Swift: the committed API client matches a fresh generation from apps/api/openapi.json (spec link, filtered paths, generated files)"
export tiers="push ci"
export inputs="apps/ios/AltuneKit/Sources/AltuneAPI apps/ios/Tools/OpenAPIGenerator apps/api/openapi.json scripts/check/swift-checks.sh scripts/check/swift-openapi-generate.sh scripts/check/swift-app.pin apps/api/scripts/nocomments"
export needs="go"
export locks="swiftpm"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/swift-checks.sh api
