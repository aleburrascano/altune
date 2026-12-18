#!/usr/bin/env bash
export name="web wire types match the go-api spec (genWireTypes --check)"
export tiers="commit push ci"
export inputs="apps/api/openapi.json apps/web/src/generated/wire.generated.ts apps/web/scripts/genWireTypes.ts apps/web/package.json apps/web/package-lock.json biome.json mise.toml scripts/check/mise-run.sh"
export needs="node"
export deps="apps/web"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/web
npm run --silent gen:wire:check
