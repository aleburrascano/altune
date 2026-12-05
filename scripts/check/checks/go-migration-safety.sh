#!/usr/bin/env bash
export name="go-api migration safety"
export tiers="push ci"
export inputs="services/go-api/migrations services/go-api/scripts"
. "$(dirname "$0")/../lib.sh"
cd services/go-api
bash scripts/migration-safety.sh
