#!/usr/bin/env bash
export name="dependency scan (osv-scanner)"
export tiers="push ci"
export inputs="@daily services/go-api/go.sum pnpm-lock.yaml client/package-lock.json apps/dashboard/package-lock.json scripts/check/vuln-scan.sh"
export needs="go"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/vuln-scan.sh --osv
