#!/usr/bin/env bash
export name="Swift: the search Shell holds no rule: no switch, ternary, else if, && or ||, value comparison or string literal"
export tiers="commit push ci"
export inputs="apps/ios/AltuneKit/Sources/AltuneSearch/Shell apps/ios/scripts/search-shell-rules.sh apps/ios/scripts/lib/swift-statements.sh apps/ios/scripts/app.pin"
export needs="git"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash "$CHECK_ROOT/apps/ios/scripts/search-shell-rules.sh" "$CHECK_ROOT"
