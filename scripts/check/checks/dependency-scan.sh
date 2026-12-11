#!/usr/bin/env bash
export name="dependency scan (osv-scanner)"
export tiers="push ci"
export inputs="@daily apps/api/go.sum scripts/check/tools/go.mod pnpm-lock.yaml apps/expo/package-lock.json apps/dashboard/package-lock.json packages/design-tokens/package-lock.json apps/web/package-lock.json scripts/check/vuln-scan.sh"
export needs="go"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/vuln-scan.sh --osv
