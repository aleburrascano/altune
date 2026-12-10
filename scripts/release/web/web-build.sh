#!/usr/bin/env bash
set -euo pipefail
. "$WT/scripts/release/web/web-app.sh"
cd "$WT/$WEB_APP_DIR"
rm -rf dist "$WT/web-release"
web_build_app
bash "$WT/scripts/release/web/deploy-web-csp-check.sh"
bash "$WT/scripts/release/web/deploy-web-pack.sh"
