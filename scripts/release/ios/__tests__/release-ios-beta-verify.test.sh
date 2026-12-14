#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/release-ios-beta-verify.sh
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
mkdir -p "$work/bin" "$work/src/Payload/Altune.app"
: > "$work/src/Payload/Altune.app/Info.plist"
(cd "$work/src" && zip -qry "$work/AltuneBeta.ipa" Payload)

cat > "$work/bin/plutil" <<'EOF'
#!/usr/bin/env bash
case "$2" in
  CFBundleIdentifier) echo "${FAKE_BUNDLE_ID:-com.altune.app.native}" ;;
  CFBundleShortVersionString) echo 0.1.0 ;;
  CFBundleVersion) echo 42 ;;
  MinimumOSVersion) echo 17.0 ;;
  *) exit 1 ;;
esac
EOF
cat > "$work/bin/codesign" <<'EOF'
#!/usr/bin/env bash
case "$1" in
  -dvv) echo "Identifier=${FAKE_SIGN_ID:-com.altune.app.native}" >&2; echo "Signature=${FAKE_SIGNATURE:-adhoc}" >&2 ;;
  --verify) exit "${FAKE_VERIFY_RC:-0}" ;;
esac
EOF
chmod +x "$work/bin"/*
failures=0
fail() { echo "FAIL $1"; failures=$((failures + 1)); }

run() {
  env -i PATH="$work/bin:$PATH" BUNDLE_ID=com.altune.app.native VERSION=0.1.0 BUILD_NUMBER=42 MIN_OS=17.0 "$@" bash "$script" "$work/AltuneBeta.ipa" 2>&1
}

out=$(run) || fail "a correct ipa was refused: $out"
case "$out" in *"Signature=adhoc"*) ;; *) fail "the codesign -dvv output was not printed: $out" ;; esac

out=$(run FAKE_BUNDLE_ID=com.altune.app) && fail "the other bundle id was accepted"
case "$out" in *"CFBundleIdentifier is 'com.altune.app', want 'com.altune.app.native'"*) ;; *) fail "wrong bundle id gave no clear error: $out" ;; esac

out=$(run VERSION=0.2.0) && fail "a wrong version was accepted"
case "$out" in *"CFBundleShortVersionString"*) ;; *) fail "wrong version gave no clear error: $out" ;; esac

out=$(run MIN_OS=15.1) && fail "a wrong minimum OS was accepted"
case "$out" in *"MinimumOSVersion"*) ;; *) fail "wrong min OS gave no clear error: $out" ;; esac

out=$(run FAKE_SIGN_ID=other) && fail "a wrong signature identifier was accepted"
case "$out" in *"signature identifier is not"*) ;; *) fail "wrong identifier gave no clear error: $out" ;; esac

out=$(run FAKE_SIGNATURE=Authority) && fail "a non ad-hoc signature was accepted"
case "$out" in *"not ad-hoc signed"*) ;; *) fail "wrong signature gave no clear error: $out" ;; esac

out=$(run FAKE_VERIFY_RC=1) && fail "a signature that does not verify was accepted"
case "$out" in *"does not verify"*) ;; *) fail "verify failure gave no clear error: $out" ;; esac

out=$(env -i PATH="$work/bin:$PATH" BUNDLE_ID=x VERSION=1 BUILD_NUMBER=1 MIN_OS=1 bash "$script" "$work/none.ipa" 2>&1) && fail "a missing ipa was accepted"
case "$out" in *"no .ipa at"*) ;; *) fail "missing ipa gave no clear error: $out" ;; esac

[ "$failures" -eq 0 ] || exit 1
echo "release-ios-beta-verify tests ok"
