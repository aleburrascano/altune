#!/usr/bin/env bash
export name="design token outputs match packages/design-tokens/tokens (build --check) and the package tests pass"
export tiers="push ci"
export inputs="packages/design-tokens apps/expo/src/shared/ui/core/theme apps/web/src/generated"
export needs="node"
export deps="packages/design-tokens"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd packages/design-tokens
npm run --silent check
npm run --silent test
