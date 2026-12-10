#!/usr/bin/env bash

set -euo pipefail

: "${RUNNER_TEMP:?RUNNER_TEMP is not set}" "${GITHUB_WORKSPACE:?GITHUB_WORKSPACE is not set}" "${GITHUB_OUTPUT:?GITHUB_OUTPUT is not set}"
IPA_NAME=${IPA_NAME:-Altune.ipa}

apps=("$RUNNER_TEMP/Altune.xcarchive/Products/Applications/"*.app)
APP=${apps[0]}
[ -e "$APP" ] || { echo "::error::no .app in the archive"; exit 1; }
echo "App=$APP"
rm -rf "${RUNNER_TEMP:?}/Payload" "${RUNNER_TEMP:?}/${IPA_NAME:?}"
mkdir -p "$RUNNER_TEMP/Payload"
cp -R "$APP" "$RUNNER_TEMP/Payload/"
bash "$GITHUB_WORKSPACE/scripts/release/ios/release-ios-sign.sh" "$RUNNER_TEMP/Payload/$(basename "$APP")"
( cd "$RUNNER_TEMP" && zip -qry "$IPA_NAME" Payload )
SIZE=$(wc -c < "$RUNNER_TEMP/$IPA_NAME" | tr -d ' ')
echo "size=$SIZE" >> "$GITHUB_OUTPUT"
echo "Built $IPA_NAME ($SIZE bytes)"
