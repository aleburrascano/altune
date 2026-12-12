#!/usr/bin/env bash
export name="icon check self-test"
export tiers="ci"
export inputs="packages/icons apps/ios/AltuneKit/Sources/AltuneIcons apps/web/src/generated/icons.ts scripts/check/lib.sh"
export needs="bash"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash packages/icons/checks/__tests__/check.test.sh
