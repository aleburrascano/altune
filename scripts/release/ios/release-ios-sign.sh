#!/usr/bin/env bash

set -euo pipefail

APP=${1:?usage: release-ios-sign.sh <path to .app>}

[ -d "$APP" ] || { echo "::error::no app at $APP"; exit 1; }

adhoc_sign() {
  codesign --force --sign - --timestamp=none --generate-entitlement-der "$@"
}

find "$APP" \( -name '*.framework' -o -name '*.dylib' \) -prune -print0 \
  | while IFS= read -r -d '' nested; do adhoc_sign "$nested"; done
adhoc_sign "$APP"
echo "Signed $APP ad hoc"
