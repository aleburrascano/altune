#!/usr/bin/env bash
# Builds APP (expo by default, or web), then runs the CSP check and packs the release.
set -euo pipefail
. "$WT/scripts/release/web/web-app.sh"
cd "$WT/$WEB_APP_DIR"
rm -rf dist "$WT/web-release"
web_build_app
bash "$WT/scripts/release/web/deploy-web-csp-check.sh"
bash "$WT/scripts/release/web/deploy-web-pack.sh"
