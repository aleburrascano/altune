#!/usr/bin/env bash
export name="every check and script lives with the app or package it serves (locality)"
export tiers="commit push ci"
export inputs="."
export needs="node"
. "$(dirname "$0")/../lib.sh"
node scripts/check/locality.mjs
