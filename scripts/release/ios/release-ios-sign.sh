#!/usr/bin/env bash

set -euo pipefail

APP=${1:?usage: release-ios-sign.sh <path to .app>   (SIGN_WIDGET=no signs an app with no widget and no App Group)}
SIGN_WIDGET=${SIGN_WIDGET:-yes}
APP_GROUP_KEY="com.apple.security.application-groups"

case "$SIGN_WIDGET" in
  yes | no) ;;
  *) echo "::error::SIGN_WIDGET must be yes or no, not '$SIGN_WIDGET'"; exit 1 ;;
esac
[ -d "$APP" ] || { echo "::error::no app at $APP"; exit 1; }

adhoc_sign() {
  codesign --force --sign - --timestamp=none --generate-entitlement-der "$@"
}

assert_app_group() {
  local entitlements
  entitlements=$(codesign -d --entitlements - --xml "$1" 2>/dev/null) || entitlements=""
  [[ "$entitlements" == *"$APP_GROUP_KEY"* ]] \
    || { echo "::error::$1 carries no App Group entitlement"; exit 1; }
}

sign_nested() {
  find "$APP" \( -name '*.framework' -o -name '*.dylib' \) -prune -print0 \
    | while IFS= read -r -d '' nested; do adhoc_sign "$nested"; done
}

if [ "$SIGN_WIDGET" = "no" ]; then
  sign_nested
  adhoc_sign "$APP"
  echo "Signed $APP ad hoc, no widget and no App Group"
  exit 0
fi

IOS_DIR="$GITHUB_WORKSPACE/apps/expo/ios"
APP_ENTITLEMENTS="$IOS_DIR/Altune/Altune.entitlements"
WIDGET_ENTITLEMENTS="$IOS_DIR/.targets/AltuneWidget/generated.entitlements"

for file in "$APP_ENTITLEMENTS" "$WIDGET_ENTITLEMENTS"; do
  [ -f "$file" ] || { echo "::error::missing entitlements file $file"; exit 1; }
done

sign_nested

WIDGET="$APP/PlugIns/AltuneWidget.appex"
[ -d "$WIDGET" ] || { echo "::error::no AltuneWidget.appex in $APP"; exit 1; }
adhoc_sign --entitlements "$WIDGET_ENTITLEMENTS" "$WIDGET"
adhoc_sign --entitlements "$APP_ENTITLEMENTS" "$APP"

assert_app_group "$WIDGET"
assert_app_group "$APP"
echo "Signed $APP and its widget with the App Group entitlement"
