#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/release-ios-sign.sh
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
mkdir -p "$work/bin"
cat > "$work/bin/codesign" <<'EOF'
#!/usr/bin/env bash
echo "codesign $*" >> "$SIGN_LOG"
EOF
chmod +x "$work/bin/codesign"
export SIGN_LOG=$work/sign.log
failures=0
fail() { echo "FAIL $1"; failures=$((failures + 1)); }

make_app() {
  rm -rf "$work/Altune.app"
  mkdir -p "$work/Altune.app/Frameworks/Lib.framework" "$work/Altune.app/Frameworks/Other.framework"
  touch "$work/Altune.app/Frameworks/Native.dylib"
}

run() {
  : > "$SIGN_LOG"
  env "$@" PATH="$work/bin:$PATH" bash "$script" "$work/Altune.app" 2>&1
}

make_app
run >/dev/null || fail "sign exited non-zero"
[ "$(grep -c '^codesign --force --sign - --timestamp=none --generate-entitlement-der ' "$SIGN_LOG")" -eq 4 ] \
  || fail "want 3 nested items and the app signed ad hoc, got: $(cat "$SIGN_LOG")"
grep -q -e '--entitlements' "$SIGN_LOG" && fail "sign passed an entitlements file: $(cat "$SIGN_LOG")"
grep -q '^codesign -d' "$SIGN_LOG" && fail "sign asserted an App Group"
[ "$(tail -1 "$SIGN_LOG")" = "codesign --force --sign - --timestamp=none --generate-entitlement-der $work/Altune.app" ] \
  || fail "the app was not signed last: $(tail -1 "$SIGN_LOG")"

out=$(env PATH="$work/bin:$PATH" bash "$script" "$work/missing.app" 2>&1) && fail "a missing app was accepted"
case "$out" in *"no app at"*) ;; *) fail "missing app gave no clear error: $out" ;; esac

out=$(env PATH="$work/bin:$PATH" bash "$script" 2>&1) && fail "no argument was accepted"
case "$out" in *"usage: release-ios-sign.sh"*) ;; *) fail "no argument gave no usage: $out" ;; esac

[ "$failures" -eq 0 ] || exit 1
echo "release-ios-sign tests ok"
