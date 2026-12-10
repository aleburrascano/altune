#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/release-ios-beta-build.sh
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
mkdir -p "$work/bin" "$work/repo/apps/ios/Altune.xcodeproj"
cat > "$work/bin/xcodebuild" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' "$@" >> "$TOOL_LOG"
EOF
chmod +x "$work/bin/xcodebuild"
export TOOL_LOG=$work/tools.log
failures=0
fail() { echo "FAIL $1"; failures=$((failures + 1)); }

run() {
  : > "$TOOL_LOG"
  ( cd "$work/repo" && env -i PATH="$work/bin:$PATH" TOOL_LOG="$TOOL_LOG" RUNNER_TEMP="$work/tmp" "$@" bash "$script" 2>&1 )
}
has() { grep -qxF -e "$1" "$TOOL_LOG" || fail "xcodebuild did not get '$1': $(tr '\n' ' ' < "$TOOL_LOG")"; }

run VERSION=0.1.0 BUILD_NUMBER=42 >/dev/null || fail "the build exited non-zero"
for arg in archive apps/ios/Altune.xcodeproj Altune Release iphoneos -skipPackagePluginValidation \
  MARKETING_VERSION=0.1.0 CURRENT_PROJECT_VERSION=42 CODE_SIGNING_ALLOWED=NO "$work/tmp/Altune.xcarchive"; do
  has "$arg"
done
grep -qxF -e '-workspace' "$TOOL_LOG" && fail "the build used a workspace"

out=$(run VERSION=0.1.0 BUILD_NUMBER=4x) && fail "a non-numeric BUILD_NUMBER was accepted"
case "$out" in *"BUILD_NUMBER '4x' is not a number"*) ;; *) fail "bad BUILD_NUMBER gave no clear error: $out" ;; esac
[ ! -s "$TOOL_LOG" ] || fail "xcodebuild still ran after a bad BUILD_NUMBER"

out=$(run BUILD_NUMBER=1) && fail "a missing VERSION was accepted"
case "$out" in *"VERSION is not set"*) ;; *) fail "missing VERSION gave no clear error: $out" ;; esac

rmdir "$work/repo/apps/ios/Altune.xcodeproj"
out=$(run VERSION=0.1.0 BUILD_NUMBER=1) && fail "a missing project was accepted"
case "$out" in *"no Xcode project"*) ;; *) fail "missing project gave no clear error: $out" ;; esac

[ "$failures" -eq 0 ] || exit 1
echo "release-ios-beta-build tests ok"
