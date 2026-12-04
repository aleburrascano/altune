#!/usr/bin/env bash
export name="client wire types match the go-api spec (genWireTypes --check)"
export tiers="push ci"
export inputs="client services/go-api/openapi.json"
export needs="node"
export deps="client"
. "$(dirname "$0")/../lib.sh"
cd client
npm run --silent gen:wire:check
