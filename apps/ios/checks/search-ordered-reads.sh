#!/usr/bin/env bash
export name="Swift: every server read in the search Shell runs in a Loader, a ReadQueue turn or a read ticket"
export tiers="commit push ci"
export inputs="apps/ios/AltuneKit/Sources/AltuneSearch/Shell apps/ios/scripts/search-ordered-reads.sh apps/ios/scripts/app.pin"
export needs="git"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash "$CHECK_ROOT/apps/ios/scripts/search-ordered-reads.sh" "$CHECK_ROOT"
