#!/usr/bin/env bash
export name="ISO/IEC 5055 coverage map matches the lint configs (iso5055)"
export tiers="push ci"
export inputs="scripts/check/iso5055 scripts/check/iso5055.mjs apps/ios/scripts/swiftlint.pin scripts/check/checks apps/api/checks apps/web/checks apps/dashboard/checks apps/expo/checks apps/ios/checks packages/design-tokens/checks packages/icons/checks packages/strings/checks apps/api/.golangci.strict.yml apps/api/_rules apps/web/eslint.config.js biome.json apps/ios/.swiftlint.yml sgconfig.yml tools/ast-grep/rules"
export needs="node"
. "$(dirname "$0")/../lib.sh"
node scripts/check/iso5055.mjs
