#!/usr/bin/env bash
export name="files generated from spec/ equal a fresh generation (spec-generated)"
export tiers="push ci"
export inputs="spec scripts/spec apps/api/platform/monitoring/internal/domain apps/api/search/internal/domain"
export needs="node go"
. "$(dirname "$0")/../lib.sh"
node scripts/spec/genspec.mjs --check
