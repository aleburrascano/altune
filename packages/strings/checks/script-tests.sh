#!/usr/bin/env bash
export name="string check self-test"
export tiers="ci"
export inputs="packages/strings apps/web/src apps/ios scripts/check/lib.sh"
export whole="it matches every key with its uses in the web and iOS sources"
export needs="bash"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash packages/strings/checks/__tests__/check.test.sh
