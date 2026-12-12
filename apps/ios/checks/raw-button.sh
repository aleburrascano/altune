#!/usr/bin/env bash
export name="Swift: no raw Button or onTapGesture outside the ActionButton wrapper"
export tiers="commit push ci"
export inputs="apps/ios/Altune apps/ios/AltuneKit/Sources apps/ios/AltuneTests apps/ios/AltuneUITests apps/ios/scripts/raw-button.sh apps/ios/scripts/app.pin"
export needs="git"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash "$CHECK_ROOT/apps/ios/scripts/raw-button.sh" "$CHECK_ROOT"
