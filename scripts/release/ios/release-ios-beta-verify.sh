#!/usr/bin/env bash

set -euo pipefail

IPA=${1:?usage: release-ios-beta-verify.sh <path to .ipa>}
BUNDLE_ID=${BUNDLE_ID:?BUNDLE_ID is not set}
VERSION=${VERSION:?VERSION is not set}
BUILD_NUMBER=${BUILD_NUMBER:?BUILD_NUMBER is not set}
MIN_OS=${MIN_OS:?MIN_OS is not set}

[ -f "$IPA" ] || { echo "::error::no .ipa at $IPA"; exit 1; }
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
unzip -q "$IPA" -d "$work"

apps=("$work/Payload/"*.app)
APP=${apps[0]}
[ -d "$APP" ] || { echo "::error::no Payload/*.app in $IPA"; exit 1; }
echo "App=$(basename "$APP")"

plist_value() {
  plutil -extract "$1" raw -o - "$APP/Info.plist"
}

expect() {
  local key=$1 want=$2 got
  got=$(plist_value "$key") || { echo "::error::Info.plist has no $key"; exit 1; }
  [ "$got" = "$want" ] || { echo "::error::$key is '$got', want '$want'"; exit 1; }
  echo "$key=$got"
}

expect CFBundleIdentifier "$BUNDLE_ID"
expect CFBundleShortVersionString "$VERSION"
expect CFBundleVersion "$BUILD_NUMBER"
expect MinimumOSVersion "$MIN_OS"

signature=$(codesign -dvv "$APP" 2>&1) || { echo "::error::codesign -dvv failed: $signature"; exit 1; }
echo "$signature"
[[ "$signature" == *"Identifier=$BUNDLE_ID"* ]] || { echo "::error::signature identifier is not $BUNDLE_ID"; exit 1; }
[[ "$signature" == *"Signature=adhoc"* ]] || { echo "::error::the app is not ad-hoc signed"; exit 1; }
codesign --verify --deep --strict "$APP" || { echo "::error::the signature does not verify"; exit 1; }
echo "Verified $(basename "$IPA"): $BUNDLE_ID v$VERSION ($BUILD_NUMBER), min iOS $MIN_OS, ad-hoc signed"
