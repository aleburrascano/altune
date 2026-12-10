#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
script=$PWD/xcodebuild-ios.sh
pin=$PWD/swift-app.pin
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

failed() { echo "FAIL $1"; fail=1; }

swift_app_dir=$(awk -F= '$1 == "swift_app_dir" { print $2 }' "$pin")

stubs=$work/stubs
mkdir -p "$stubs"
cat >"$stubs/xcodebuild" <<'STUB'
#!/usr/bin/env bash
if [ "$1" = -version ]; then printf 'Xcode 27.2\nBuild version 1\n'; exit 0; fi
printf '%s\n' "$*" >>"$STUB_LOG"
prev=""
for arg in "$@"; do
  [ "$prev" = -resultBundlePath ] && mkdir -p "$arg"
  prev=$arg
done
if [ "$1" = "$STUB_FAIL" ]; then
  for n in $(seq 1 300); do echo "log line $n"; done
  echo "error: something broke"
  exit 65
fi
echo "ok"
STUB
cat >"$stubs/xcrun" <<'STUB'
#!/usr/bin/env bash
if [ "$1" = xcresulttool ]; then
  printf '%s\n' "xcresulttool $*" >>"$STUB_LOG"
  [ "${STUB_XCRESULT_FAIL:-}" = 1 ] && { echo "xcresulttool: broken bundle"; exit 1; }
  out=""
  for arg in "$@"; do [ "$prev" = --output-path ] && out=$arg; prev=$arg; done
  for name in $STUB_SCREENS; do : >"$out/$name"; done
  exit 0
fi
if [ "$2" = bootstatus ]; then
  printf '%s\n' "simctl $2 $3 $4" >>"$STUB_LOG"
  [ "${STUB_BOOT_FAIL:-}" = 1 ] && { echo "bootstatus: the device never booted"; exit 1; }
  exit 0
fi
cat "$STUB_DEVICES"
STUB
chmod +x "$stubs/xcodebuild" "$stubs/xcrun"

devices=$work/devices
cat >"$devices" <<'LIST'
== Devices ==
-- iOS 18.2 --
    iPhone 16 (AAAAAAAA-0000-0000-0000-000000000001) (Shutdown)
-- iOS 27.0 --
    iPad Pro (BBBBBBBB-0000-0000-0000-000000000002) (Shutdown)
    iPhone 17 (CCCCCCCC-0000-0000-0000-000000000003) (Shutdown)
    iPhone 17 Pro (DDDDDDDD-0000-0000-0000-000000000004) (Booted)
-- watchOS 27.0 --
    Apple Watch iPhone-like (EEEEEEEE-0000-0000-0000-000000000005) (Shutdown)
LIST

new_repo() {
  local dir=$1
  mkdir -p "$dir/scripts/check" "$dir/$swift_app_dir/Altune.xcodeproj"
  cp "$script" "$dir/scripts/check/xcodebuild-ios.sh"
  cp "$pin" "$dir/scripts/check/swift-app.pin"
  git -C "$dir" init -q
}

OUT=""; CODE=0
run_script() {
  local dir=$1; shift
  : >"$work/log"
  OUT=$(cd "$dir" && PATH="$stubs:/usr/bin:/bin" STUB_LOG="$work/log" STUB_DEVICES="${STUB_DEVICES:-$devices}" STUB_FAIL="${STUB_FAIL:-none}" bash scripts/check/xcodebuild-ios.sh "$@" 2>&1); CODE=$?
}
expect() { [ "$CODE" = "$1" ] || { failed "want exit $1 got $CODE: $2"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; }; }
expect_out() { grep -qF -- "$1" <<<"$OUT" || failed "output should mention '$1': $OUT"; }
expect_log() { grep -qF -- "$1" "$work/log" || failed "the log should hold '$1': $(cat "$work/log")"; }

repo=$work/repo
new_repo "$repo"

run_script "$repo"
expect 1 "a run with no screen captures fails"
expect_out "attached no screen captures"

STUB_SCREENS="Home-light.png Home-dark.png manifest.json" run_script "$repo"
expect 0 "build and test pass"
expect_out "the Altune app builds and its tests pass"
expect_log "build -project $swift_app_dir/Altune.xcodeproj -scheme Altune -destination id=DDDDDDDD-0000-0000-0000-000000000004"
expect_log "test -project $swift_app_dir/Altune.xcodeproj"
expect_log "-skipPackagePluginValidation"
expect_log "CODE_SIGN_IDENTITY=-"
[ "$(grep -c -E '^(build|test) ' "$work/log")" = 2 ] || failed "exactly one build and one test run: $(cat "$work/log")"
expect_log "-resultBundlePath"
expect_log "xcresulttool export attachments"
expect_out "exported 2 screen captures"
expect_log "simctl bootstatus DDDDDDDD-0000-0000-0000-000000000004 -b"
[ "$(grep -n -E '^(simctl|build|test) ' "$work/log" | cut -d: -f2 | cut -d' ' -f1 | tr '\n' ' ')" = "build simctl test " ] \
  || failed "the simulator is warmed after the build and before the test: $(cat "$work/log")"

STUB_BOOT_FAIL=1 STUB_SCREENS="a.png" run_script "$repo"
expect 1 "a simulator that never boots fails the run"
expect_out "the simulator did not finish booting"
expect_out "the device never booted"
grep -q "^test " "$work/log" && failed "tests must not run on a simulator that is not ready"

STUB_XCRESULT_FAIL=1 run_script "$repo"
expect 1 "a failing export fails the run"
expect_out "exporting the screen captures FAILED"

STUB_FAIL='build' run_script "$repo"
expect 1 "a failing build fails the run"
expect_out "xcodebuild build FAILED"
expect_out "error: something broke"
grep -q "^test " "$work/log" && failed "tests must not run after a failed build"

STUB_FAIL='test' run_script "$repo"
expect 1 "a failing test run fails the run"
expect_out "xcodebuild test FAILED"
expect_log "xcresulttool export attachments"
expect_out "log line 300"
grep -qF "log line 100" <<<"$OUT" && failed "only the end of the log is printed"

printf '%s\n' '== Devices ==' '-- iOS 27.0 --' >"$work/none"
STUB_DEVICES="$work/none" run_script "$repo"
expect 1 "no iPhone simulator fails the run"
expect_out "no iPhone simulator is available"
[ ! -s "$work/log" ] || failed "nothing is built without a simulator"

bare=$work/bare
mkdir -p "$bare/scripts/check"
cp "$script" "$bare/scripts/check/xcodebuild-ios.sh"
cp "$pin" "$bare/scripts/check/swift-app.pin"
git -C "$bare" init -q
run_script "$bare"
expect 1 "a missing project fails the run"
expect_out "Altune.xcodeproj does not exist"

OUT=$(cd "$repo" && PATH="/usr/bin:/bin" bash scripts/check/xcodebuild-ios.sh 2>&1); CODE=$?
expect 1 "a missing Xcode fails instead of skipping"
expect_out "xcodebuild is not installed"

OUT=$(bash "$script" extra 2>&1); CODE=$?
expect 2 "an argument prints the usage"
expect_out "usage:"

[ $fail = 0 ] && echo "xcodebuild-ios.test.sh: all cases pass"
exit $fail
