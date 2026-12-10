#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
here=$PWD
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
mkdir -p "$work/bin" "$work/ws/scripts/release/ios" "$work/tmp"
cp "$here/release-ios-package.sh" "$work/ws/scripts/release/ios/"
cat > "$work/ws/scripts/release/ios/release-ios-sign.sh" <<'EOF'
#!/usr/bin/env bash
echo "sign ${SIGN_WIDGET:-} $*" >> "$SIGN_LOG"
EOF
export SIGN_LOG=$work/sign.log
failures=0
fail() { echo "FAIL $1"; failures=$((failures + 1)); }

run() {
  : > "$work/output"
  env -i PATH="$PATH" RUNNER_TEMP="$work/tmp" GITHUB_WORKSPACE="$work/ws" GITHUB_OUTPUT="$work/output" SIGN_LOG="$SIGN_LOG" "$@" \
    bash "$work/ws/scripts/release/ios/release-ios-package.sh" 2>&1
}

out=$(run) && fail "a missing archive was accepted"
case "$out" in *"no .app in the archive"*) ;; *) fail "missing archive gave no clear error: $out" ;; esac

mkdir -p "$work/tmp/Altune.xcarchive/Products/Applications/Altune.app"
echo x > "$work/tmp/Altune.xcarchive/Products/Applications/Altune.app/Info.plist"

run SIGN_WIDGET=no IPA_NAME=AltuneBeta.ipa >/dev/null || fail "the Beta package exited non-zero"
[ -f "$work/tmp/AltuneBeta.ipa" ] || fail "no AltuneBeta.ipa"
unzip -l "$work/tmp/AltuneBeta.ipa" | grep -q 'Payload/Altune.app/Info.plist' || fail "the .ipa has no Payload/Altune.app"
[ "$(cat "$work/output")" = "size=$(wc -c < "$work/tmp/AltuneBeta.ipa" | tr -d ' ')" ] || fail "size output is $(cat "$work/output")"
grep -q "^sign no $work/tmp/Payload/Altune.app$" "$SIGN_LOG" || fail "the sign script did not get SIGN_WIDGET=no and the copied app: $(cat "$SIGN_LOG")"

run >/dev/null || fail "the default package exited non-zero"
[ -f "$work/tmp/Altune.ipa" ] || fail "the default name is not Altune.ipa"

[ "$failures" -eq 0 ] || exit 1
echo "release-ios-package tests ok"
