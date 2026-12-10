#!/usr/bin/env bash

set -euo pipefail

root=$(cd "$(dirname "$0")/../../.." && pwd)
. "$root/scripts/release/web/web-app.sh"
dist=$root/$WEB_APP_DIR/dist
entry=$(grep -oE "$WEB_ENTRY_ERE" "$dist/index.html" | head -1 || true)
[ -n "$entry" ] || { echo "::error::$WEB_APP_DIR/dist/index.html names no entry bundle matching $WEB_ENTRY_ERE"; exit 1; }
echo "entry=$entry" >> "$GITHUB_OUTPUT"
mkdir -p "$root/web-release"
tar -czf "$root/web-release/web.tgz" -C "$dist" .
cp "$root/scripts/release/web/web-release.sh" "$root/web-release/"
