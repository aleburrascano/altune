#!/usr/bin/env bash
export name="every feature file is wired on each present platform and every catalog item has one owner (catalog)"
export tiers="push ci"
export inputs="spec apps/api/openapi.json apps/web/src apps/ios/Altune apps/ios/AltuneKit/Sources apps/ios/AltuneKit/Tests apps/ios/AltuneTests packages/strings packages/icons scripts/catalog scripts/spec"
export needs="node"
export deps="."
. "$(dirname "$0")/../lib.sh"
node scripts/catalog/cli.mjs
