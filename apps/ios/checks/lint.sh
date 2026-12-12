#!/usr/bin/env bash
export name="Swift: every file of the app passes SwiftLint --strict"
export tiers="ci"
export inputs="apps/ios apps/ios/scripts/checks.sh apps/ios/scripts/app.pin apps/ios/scripts/swiftlint.pin"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash "$CHECK_ROOT/apps/ios/scripts/checks.sh" lint
