#!/usr/bin/env bash
export name="every response field is used by each client or declared absent with a why (wire-usage)"
export tiers="push ci"
export inputs="apps/api/openapi.json apps/web/src apps/web/tsconfig.json apps/expo/src apps/expo/tsconfig.json apps/ios/Altune apps/ios/AltuneKit/Sources spec/wire scripts/wire"
export needs="node"
export deps="apps/web apps/expo"
. "$(dirname "$0")/../lib.sh"
node scripts/wire/usage.mjs
