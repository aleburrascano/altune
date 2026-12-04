#!/usr/bin/env bash
export name="deploy-web smoke host lists match the Caddyfile (deploy-web-hosts-check)"
export tiers="push ci"
export inputs="services/go-api/deploy .gitea scripts/release/web"
. "$(dirname "$0")/../lib.sh"
bash scripts/release/web/deploy-web-hosts-check.sh
