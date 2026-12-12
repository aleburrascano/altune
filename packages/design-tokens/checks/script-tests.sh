#!/usr/bin/env bash
export name="design token check self-test"
export tiers="ci"
export inputs="packages/design-tokens apps/expo/src/shared/ui/core/theme apps/web/src/generated scripts/check/lib.sh"
export needs="bash"
export deps="packages/design-tokens"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash packages/design-tokens/checks/__tests__/check.test.sh
