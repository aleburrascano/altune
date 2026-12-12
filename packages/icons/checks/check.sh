#!/usr/bin/env bash
export name="icon outputs match packages/icons/icons.json (build --check) and the package tests pass"
export tiers="push ci"
export inputs="packages/icons apps/ios/AltuneKit/Sources/AltuneIcons apps/web/src/generated/icons.ts"
export needs="node"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd packages/icons
npm run --silent check
npm run --silent test
