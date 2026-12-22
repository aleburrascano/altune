#!/usr/bin/env bash
export name="Swift: every search test suite has a time limit, so no test holds the run forever"
export tiers="commit push ci"
export inputs="apps/ios/AltuneKit/Tests/AltuneSearchTests apps/ios/scripts/search-suite-limits.sh apps/ios/scripts/app.pin"
export needs="git"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash "$CHECK_ROOT/apps/ios/scripts/search-suite-limits.sh" "$CHECK_ROOT"
