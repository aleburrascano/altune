#!/usr/bin/env bash
export name="string outputs match packages/strings/en (build --check), every key is used as declared, and the package tests pass"
export tiers="push ci"
export inputs="packages/strings apps/web/src apps/ios"
export needs="node"
. "$(dirname "$0")/../lib.sh"
cd packages/strings
npm run --silent check
npm run --silent usage
npm run --silent test
