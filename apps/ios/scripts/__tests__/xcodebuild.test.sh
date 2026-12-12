#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
script=$PWD/xcodebuild.sh
pin=$PWD/app.pin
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
  if [ -n "${STUB_ATTACH:-}" ]; then
    entries=""
    for pair in $STUB_ATTACH; do
      : >"$out/${pair%%=*}"
      entries="$entries{\"exportedFileName\":\"${pair%%=*}\",\"suggestedHumanReadableName\":\"${pair#*=}\"},"
    done
    printf '[{"testIdentifier":"T","attachments":[%s]}]\n' "${entries%,}" >"$out/manifest.json"
  fi
  [ "${STUB_BAD_MANIFEST:-}" = 1 ] && echo "not json" >"$out/manifest.json"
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
  mkdir -p "$dir/apps/ios/scripts" "$dir/$swift_app_dir/Altune.xcodeproj"
  cp "$script" "$dir/apps/ios/scripts/xcodebuild.sh"
  cp "$pin" "$dir/apps/ios/scripts/app.pin"
  git -C "$dir" init -q
}

add_ui_tests() {
  local ui=$1/$swift_app_dir/AltuneUITests
  mkdir -p "$ui"
  cat >"$ui/ScreenCaptureTests.swift" <<'SWIFT'
import XCTest

@MainActor
final class ScreenCaptureTests: XCTestCase {
    func testA() {}
    func testB() {}
    func testC() {}
    private func helper() {}
}
SWIFT
  cat >"$ui/MoreTests.swift" <<'SWIFT'
import XCTest

final class MoreTests: XCTestCase {
    func testD() {}
    func testE() {}
}
SWIFT
}

OUT=""; CODE=0
run_script() {
  local dir=$1; shift
  : >"$work/log"
  OUT=$(cd "$dir" && PATH="$stubs:/usr/bin:/bin" STUB_LOG="$work/log" STUB_DEVICES="${STUB_DEVICES:-$devices}" STUB_FAIL="${STUB_FAIL:-none}" bash apps/ios/scripts/xcodebuild.sh "$@" 2>&1); CODE=$?
}
expect() { [ "$CODE" = "$1" ] || { failed "want exit $1 got $CODE: $2"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; }; }
expect_out() { grep -qF -- "$1" <<<"$OUT" || failed "output should mention '$1': $OUT"; }
expect_log() { grep -qF -- "$1" "$work/log" || failed "the log should hold '$1': $(cat "$work/log")"; }

repo=$work/repo
new_repo "$repo"
add_ui_tests "$repo"

run_script "$repo"
expect 1 "a run with no screen captures fails"
expect_out "attached no screen captures"

uuid=01234567-89AB-CDEF-0123-456789ABCDEF
STUB_ATTACH="AAA.png=Home-light_0_$uuid.png BBB.png=Home-dark_0_$uuid.png" run_script "$repo"
expect 0 "build and test pass"
screens_dir=$repo/$swift_app_dir/DerivedData/Results/screens/shard-1-of-1
[ -f "$screens_dir/Home-light.png" ] && [ -f "$screens_dir/Home-dark.png" ] && [ ! -e "$screens_dir/AAA.png" ] \
  || failed "the exported captures are named after their screens, not by a random id: $(ls "$screens_dir")"
expect_out "the Altune app builds and its tests pass"
expect_log "build-for-testing -project $swift_app_dir/Altune.xcodeproj -scheme Altune -destination id=DDDDDDDD-0000-0000-0000-000000000004"
expect_log "test-without-building -project $swift_app_dir/Altune.xcodeproj"
grep -q -e '-skipPackagePluginValidation' -e '-resolvePackageDependencies' "$work/log" && failed "the app has no build plugin, so xcodebuild neither skips plugin validation nor resolves packages on its own: $(cat "$work/log")"
expect_log "CODE_SIGN_IDENTITY=-"
[ "$(grep -c -E '^(build-for-testing|test-without-building) ' "$work/log")" = 2 ] || failed "exactly one build and one test run: $(cat "$work/log")"
grep -qE -- '-(only|skip)-testing' "$work/log" && failed "an unsharded run runs every test, with no filter: $(cat "$work/log")"
expect_log "-resultBundlePath"
expect_log "xcresulttool export attachments"
expect_out "exported 2 screen captures"
expect_out "to $repo/$swift_app_dir/DerivedData/Results/screens/shard-1-of-1"
expect_log "simctl bootstatus DDDDDDDD-0000-0000-0000-000000000004 -b"
[ "$(grep -c '^simctl ' "$work/log")" = 1 ] || failed "the simulator boots once: $(cat "$work/log")"
grep -q '^test-without-building ' "$work/log" && [ "$(grep -n -E '^(simctl|test-without-building) ' "$work/log" | head -1 | cut -d: -f2 | cut -d' ' -f1)" = simctl ] \
  || failed "the simulator is booted before the test starts: $(cat "$work/log")"
expect_out "booting simulator DDDDDDDD-0000-0000-0000-000000000004 in the background while the app builds"

STUB_ATTACH="AAA.png=Home-light_0_$uuid.png BBB.png=Home-light_0_$uuid.png" run_script "$repo"
expect 1 "two captures with one name fail the run"
expect_out "two captures are named Home-light"

STUB_SCREENS="a.png" STUB_BAD_MANIFEST=1 run_script "$repo"
expect 1 "a manifest that is not xcresulttool's fails the run"
expect_out "cannot be named after their screens"

STUB_BOOT_FAIL=1 STUB_SCREENS="a.png" run_script "$repo"
expect 1 "a simulator that never boots fails the run"
expect_out "the simulator did not finish booting"
expect_out "the device never booted"
grep -q "^test-without-building " "$work/log" && failed "tests must not run on a simulator that is not ready"

STUB_XCRESULT_FAIL=1 run_script "$repo"
expect 1 "a failing export fails the run"
expect_out "exporting the screen captures FAILED"

STUB_FAIL='build-for-testing' run_script "$repo"
expect 1 "a failing build fails the run"
expect_out "xcodebuild build-for-testing FAILED"
expect_out "error: something broke"
grep -q "^test-without-building " "$work/log" && failed "tests must not run after a failed build"

STUB_FAIL='test-without-building' run_script "$repo"
expect 1 "a failing test run fails the run"
expect_out "xcodebuild test-without-building FAILED"
expect_log "xcresulttool export attachments"
expect_out "log line 300"
grep -qF "log line 100" <<<"$OUT" && failed "only the end of the log is printed"

shard_filters() {
  STUB_SCREENS="x.png" run_script "$repo" --shard "$1"
  expect 0 "shard $1 passes"
  grep '^test-without-building ' "$work/log" | tr ' ' '\n' | grep -E '^-(only|skip)-testing:' | tr '\n' ' '
}
ui=AltuneUITests/ScreenCaptureTests more=AltuneUITests/MoreTests
got=$(shard_filters 1/3)
[ "$got" = "-only-testing:AltuneTests -only-testing:$more/testD -only-testing:$ui/testB " ] || failed "shard 1/3 runs AltuneTests, testD and testB, got: $got"
got=$(shard_filters 2/3)
[ "$got" = "-only-testing:$more/testE -only-testing:$ui/testC " ] || failed "shard 2/3 runs testE and testC, got: $got"
got=$(shard_filters 3/3)
want="-skip-testing:$more/testD -skip-testing:$more/testE -skip-testing:$ui/testB -skip-testing:$ui/testC -only-testing:AltuneUITests "
[ "$got" = "$want" ] || failed "shard 3/3 takes every UI test the others do not name, got: $got"
STUB_SCREENS="x.png" run_script "$repo" --shard 3/3
expect_out "exported 1 screen captures to $repo/$swift_app_dir/DerivedData/Results/screens/shard-3-of-3"

STUB_SCREENS="" run_script "$repo" --shard 1/3
expect 1 "the shard that runs AltuneTests and exports no captures fails"
expect_out "attached no screen captures"

STUB_SCREENS="" run_script "$repo" --shard 3/4
expect 0 "a shard that does not run AltuneTests passes without captures"
expect_out "does not run AltuneTests"

noui=$work/noui
new_repo "$noui"
STUB_SCREENS="" run_script "$noui" --shard 1/3
expect 1 "AltuneTests with no captures fails even when there are no UI tests"
STUB_SCREENS="x.png" run_script "$noui" --shard 2/3
expect 1 "a shard with nothing to run fails instead of running every test"
expect_out "has no tests to run"
[ ! -s "$work/log" ] || failed "nothing is built for an empty shard: $(cat "$work/log")"

for bad in "0/3" "4/3" "a/b" "1-3" "1/0"; do
  run_script "$repo" --shard "$bad"
  expect 2 "--shard $bad is refused"
  expect_out "usage:"
done
run_script "$repo" --shard
expect 2 "--shard without a value is refused"

printf '%s\n' '== Devices ==' '-- iOS 27.0 --' >"$work/none"
STUB_DEVICES="$work/none" run_script "$repo"
expect 1 "no iPhone simulator fails the run"
expect_out "no iPhone simulator is available"
[ ! -s "$work/log" ] || failed "nothing is built without a simulator"

bare=$work/bare
mkdir -p "$bare/apps/ios/scripts"
cp "$script" "$bare/apps/ios/scripts/xcodebuild.sh"
cp "$pin" "$bare/apps/ios/scripts/app.pin"
git -C "$bare" init -q
run_script "$bare"
expect 1 "a missing project fails the run"
expect_out "Altune.xcodeproj does not exist"

OUT=$(cd "$repo" && PATH="/usr/bin:/bin" bash apps/ios/scripts/xcodebuild.sh 2>&1); CODE=$?
expect 1 "a missing Xcode fails instead of skipping"
expect_out "xcodebuild is not installed"

OUT=$(bash "$script" extra 2>&1); CODE=$?
expect 2 "an argument prints the usage"
expect_out "usage:"

[ $fail = 0 ] && echo "xcodebuild.test.sh: all cases pass"
exit $fail
