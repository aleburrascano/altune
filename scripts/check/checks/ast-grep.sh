#!/usr/bin/env bash
export name="ast-grep structural rules"
export tiers="push ci"
export inputs="sgconfig.yml rules rule-tests apps/web apps/ios apps/dashboard packages"
export needs="ast-grep"
. "$(dirname "$0")/../lib.sh"
ast-grep test --skip-snapshot-tests
ast-grep scan apps/web/src apps/web/testing apps/ios/src apps/ios/jest apps/ios/__tests__ apps/dashboard/src packages
