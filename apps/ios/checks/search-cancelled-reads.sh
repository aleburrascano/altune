#!/usr/bin/env bash
export name="Swift: the search Shell leaves every failed or cancelled read to the Core rule"
export tiers="commit push ci"
export inputs="apps/ios/AltuneKit/Sources/AltuneSearch/Shell apps/ios/scripts/search-cancelled-reads.sh apps/ios/scripts/lib/swift-statements.sh apps/ios/scripts/app.pin"
export needs="git"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash "$CHECK_ROOT/apps/ios/scripts/search-cancelled-reads.sh" "$CHECK_ROOT"
