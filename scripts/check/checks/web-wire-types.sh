#!/usr/bin/env bash
export name="web wire types match the go-api spec (genWireTypes --check)"
export tiers="commit push ci"
export inputs="apps/web apps/api/openapi.json"
export needs="node"
export deps="apps/web"
. "$(dirname "$0")/../lib.sh"
cd apps/web
npm run --silent gen:wire:check
