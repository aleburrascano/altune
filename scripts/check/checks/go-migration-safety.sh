#!/usr/bin/env bash
export name="go-api migration safety"
export tiers="push ci"
export inputs="apps/api/migrations apps/api/scripts"
. "$(dirname "$0")/../lib.sh"
cd apps/api
bash scripts/migration-safety.sh
