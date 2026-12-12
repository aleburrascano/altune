#!/usr/bin/env bash
export name="Swift: the committed API client matches a fresh generation from apps/api/openapi.json (spec link, filtered paths, generated files)"
export tiers="ci"
export inputs="apps/ios/AltuneKit/Sources/AltuneAPI apps/ios/Tools/OpenAPIGenerator apps/api/openapi.json apps/ios/scripts/checks.sh apps/ios/scripts/openapi-generate.sh apps/ios/scripts/app.pin apps/api/scripts/nocomments"
export needs="go"
export locks="swiftpm"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash "$CHECK_ROOT/apps/ios/scripts/checks.sh" api
