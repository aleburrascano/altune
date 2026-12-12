#!/usr/bin/env bash
export name="generated outputs are fresh: the spec catalogs, the SLO files, design tokens and icons (generated-fresh)"
export tiers="commit"
export inputs="spec scripts/spec packages/design-tokens packages/icons apps/api/platform/monitoring/internal/domain apps/api/platform/monitoring/internal/adapters/persistence/testdata apps/api/search/internal/domain apps/api/shared/apierror apps/api/shared/httpserver apps/api/auth/internal apps/api/go.mod apps/web/src/generated apps/web/src/shared/failure/core apps/ios/AltuneKit/Sources/AltuneTelemetry/Core apps/ios/AltuneKit/Sources/AltuneShared apps/ios/AltuneKit/Sources/AltuneIcons apps/expo/src/shared/ui/core/theme mise.toml"
export needs="node go mise"
export deps=". packages/design-tokens"
. "$(dirname "$0")/../lib.sh"
go_pin apps/api
status=0
node scripts/spec/genspec.mjs --check || status=1
node scripts/spec/genslo.mjs --check || status=1
(cd packages/design-tokens && npm run --silent check) || status=1
(cd packages/icons && npm run --silent check) || status=1
exit "$status"
