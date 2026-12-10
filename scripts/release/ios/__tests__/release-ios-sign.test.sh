#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/release-ios-sign.sh
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
mkdir -p "$work/bin" "$work/ws/apps/expo/ios/Altune" "$work/ws/apps/expo/ios/.targets/AltuneWidget"
cat > "$work/bin/codesign" <<'EOF'
#!/usr/bin/env bash
echo "codesign $*" >> "$SIGN_LOG"
case "$1" in
  -d) [ -z "${FAKE_APP_GROUP:-}" ] || echo "<key>com.apple.security.application-groups</key>" ;;
esac
EOF
chmod +x "$work/bin/codesign"
export SIGN_LOG=$work/sign.log
failures=0
fail() { echo "FAIL $1"; failures=$((failures + 1)); }

make_app() {
  rm -rf "$work/Altune.app"
  mkdir -p "$work/Altune.app/Frameworks/Lib.framework" "$work/Altune.app/Frameworks/Other.framework"
  touch "$work/Altune.app/Frameworks/Native.dylib"
  [ "${1:-}" != widget ] || mkdir -p "$work/Altune.app/PlugIns/AltuneWidget.appex"
}

run() {
  : > "$SIGN_LOG"
  env "$@" PATH="$work/bin:$PATH" GITHUB_WORKSPACE="$work/ws" bash "$script" "$work/Altune.app" 2>&1
}

make_app
run SIGN_WIDGET=no >/dev/null || fail "Beta sign with no widget and no entitlements files exited non-zero"
[ "$(grep -c '^codesign --force --sign - --timestamp=none --generate-entitlement-der ' "$SIGN_LOG")" -eq 4 ] \
  || fail "want 3 nested items and the app signed ad hoc, got: $(cat "$SIGN_LOG")"
grep -q -e '--entitlements' "$SIGN_LOG" && fail "Beta sign passed an entitlements file: $(cat "$SIGN_LOG")"
grep -q '^codesign -d' "$SIGN_LOG" && fail "Beta sign asserted an App Group"
[ "$(tail -1 "$SIGN_LOG")" = "codesign --force --sign - --timestamp=none --generate-entitlement-der $work/Altune.app" ] \
  || fail "the app was not signed last: $(tail -1 "$SIGN_LOG")"

out=$(run SIGN_WIDGET=maybe) && fail "SIGN_WIDGET=maybe was accepted"
case "$out" in *"SIGN_WIDGET must be yes or no"*) ;; *) fail "bad SIGN_WIDGET gave no clear error: $out" ;; esac

out=$(env PATH="$work/bin:$PATH" SIGN_WIDGET=no bash "$script" "$work/missing.app" 2>&1) && fail "a missing app was accepted"
case "$out" in *"no app at"*) ;; *) fail "missing app gave no clear error: $out" ;; esac

make_app
out=$(run) && fail "the Expo path ran without its entitlements files"
case "$out" in *"missing entitlements file"*) ;; *) fail "Expo path gave no clear error: $out" ;; esac

touch "$work/ws/apps/expo/ios/Altune/Altune.entitlements" "$work/ws/apps/expo/ios/.targets/AltuneWidget/generated.entitlements"
make_app
out=$(run FAKE_APP_GROUP=1) && fail "the Expo path ran with no widget"
case "$out" in *"no AltuneWidget.appex"*) ;; *) fail "no-widget gave no clear error: $out" ;; esac

make_app widget
run FAKE_APP_GROUP=1 >/dev/null || fail "Expo sign with a widget failed"
[ "$(grep -c -e 'der --entitlements' "$SIGN_LOG")" -eq 2 ] || fail "Expo sign did not sign the widget and the app with entitlements: $(cat "$SIGN_LOG")"

make_app widget
out=$(run) && fail "Expo sign passed with no App Group in the signature"
case "$out" in *"carries no App Group entitlement"*) ;; *) fail "missing App Group gave no clear error: $out" ;; esac

[ "$failures" -eq 0 ] || exit 1
echo "release-ios-sign tests ok"
