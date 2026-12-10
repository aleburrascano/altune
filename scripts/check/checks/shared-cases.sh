#!/usr/bin/env bash
export name="every shared test case file is loaded by both the web and the Swift tests (shared-cases)"
export tiers="push ci"
export inputs="packages/test-cases apps/web apps/ios/AltuneKit/Tests scripts/check/shared-cases.mjs"
export needs="node"
. "$(dirname "$0")/../lib.sh"
node scripts/check/shared-cases.mjs
