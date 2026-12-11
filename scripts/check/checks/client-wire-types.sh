#!/usr/bin/env bash
export name="client wire types match the go-api spec (genWireTypes --check)"
export tiers="commit push ci"
export inputs="apps/expo apps/api/openapi.json"
export needs="node"
export deps="apps/expo"
. "$(dirname "$0")/../lib.sh"
cd apps/expo
npm run --silent gen:wire:check
