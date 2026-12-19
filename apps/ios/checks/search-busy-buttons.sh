#!/usr/bin/env bash
export name="Swift: every search screen button that starts work is disabled while it runs"
export tiers="commit push ci"
export inputs="apps/ios/Altune/Screens/Search apps/ios/Altune/Screens/Favorites apps/ios/Altune/Screens/Components apps/ios/scripts/search-busy-buttons.sh apps/ios/scripts/app.pin"
export needs="git"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash "$CHECK_ROOT/apps/ios/scripts/search-busy-buttons.sh" "$CHECK_ROOT"
