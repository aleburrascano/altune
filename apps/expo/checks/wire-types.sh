#!/usr/bin/env bash
export name="client wire types match the go-api spec (genWireTypes --check)"
export tiers="commit push ci"
export inputs="apps/expo apps/api/openapi.json"
export needs="node"
export deps="apps/expo"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cd apps/expo
npm run --silent gen:wire:check
