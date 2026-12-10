#!/usr/bin/env bash
set -euo pipefail
cd "$WT/apps/expo"
rm -rf dist "$WT/web-release"
npx expo export -p web --clear
bash "$WT/scripts/release/web/deploy-web-csp-check.sh"
bash "$WT/scripts/release/web/deploy-web-pack.sh"
