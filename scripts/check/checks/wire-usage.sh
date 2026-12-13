#!/usr/bin/env bash
export name="every client that consumes a route uses each response field or declares it absent with a why (wire-usage)"
export tiers="push ci"
export inputs="apps/api/openapi.json apps/web/src apps/web/tsconfig.json apps/ios/Altune apps/ios/AltuneKit/Sources apps/api/overseer scripts/ops spec/features spec/wire scripts/wire"
export needs="node"
export deps="apps/web"
. "$(dirname "$0")/../lib.sh"
node scripts/wire/usage.mjs
