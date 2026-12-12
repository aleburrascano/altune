#!/usr/bin/env bash
export name="files generated from spec/ equal a fresh generation (spec-generated)"
export tiers="push ci"
export inputs="spec scripts/spec apps/api/platform/monitoring/internal/domain apps/api/platform/monitoring/internal/adapters/persistence/testdata apps/api/search/internal/domain apps/api/shared/apierror apps/api/shared/httpserver apps/api/auth/internal apps/api/go.mod apps/web/src/generated apps/web/src/shared/failure/core apps/ios/AltuneKit/Sources/AltuneTelemetry/Core apps/ios/AltuneKit/Sources/AltuneShared mise.toml"
export needs="node go mise"
export deps="."
. "$(dirname "$0")/../lib.sh"
go_pin apps/api
bash scripts/spec/__tests__/genspec.test.sh
bash scripts/spec/__tests__/genslo.test.sh
node scripts/spec/genslo.mjs --check scripts/spec/__tests__/fixtures/slo
node scripts/spec/genslo.mjs --check
node scripts/spec/genspec.mjs --check
