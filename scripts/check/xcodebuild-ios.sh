#!/usr/bin/env bash
set -euo pipefail

usage="usage: xcodebuild-ios.sh   run from the repo root on a Mac (the GitHub macos-26 runner, or a developer Mac): xcodebuild build, then xcodebuild test, of the Altune scheme on the newest iOS simulator that has an iPhone, ad-hoc signed (no certificate or team; the simulator Keychain needs the entitlements an ad-hoc signature carries) and with package plugins allowed; the test run's .xcresult attachments (AltuneUITests screen captures) are exported to DerivedData/Results/screens even when the tests fail, and a run with no captures fails, so the screens cannot silently stop being produced; any failure prints the end of the log and exits 1, and a missing Xcode or simulator fails too, so the PR check goes red instead of passing without running"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }

root=$(CDPATH='' cd -- "$(dirname "$0")/../.." >/dev/null 2>&1 && git rev-parse --show-toplevel 2>/dev/null) \
  || { echo "xcodebuild-ios: no git checkout was found above $(dirname "$0"), so nothing was built" >&2; exit 2; }
cd "$root"
. "$root/scripts/check/swift-app.pin"

project=$swift_app_dir/Altune.xcodeproj
scheme=Altune
derived=$root/$swift_app_dir/DerivedData
log_tail_lines=120
results=$derived/Results

command -v xcodebuild >/dev/null 2>&1 \
  || { echo "xcodebuild-ios: xcodebuild is not installed on this runner, so the iOS app was not built" >&2; exit 1; }
[ -d "$project" ] \
  || { echo "xcodebuild-ios: $project does not exist, so the iOS app was not built" >&2; exit 1; }

newest_iphone_udid() {
  xcrun simctl list devices available | awk '
    /^-- iOS/ { in_ios = 1; next }
    /^--/ { in_ios = 0; next }
    in_ios && /iPhone/ && match($0, /\([0-9A-F-][0-9A-F-]*\)/) { udid = substr($0, RSTART + 1, RLENGTH - 2) }
    END { print udid }
  '
}

udid=$(newest_iphone_udid)
[ -n "$udid" ] \
  || { echo "xcodebuild-ios: no iPhone simulator is available on this runner (xcrun simctl list devices available), so the iOS app was not built" >&2; exit 1; }

rm -rf "$results"
mkdir -p "$derived" "$results"
echo "xcodebuild-ios: $(xcodebuild -version | tr '\n' ' ')on simulator $udid"

run_action() {
  local action=$1 log=$derived/$1.log
  echo "xcodebuild-ios: xcodebuild $action"
  if xcodebuild "$action" \
    -project "$project" \
    -scheme "$scheme" \
    -destination "id=$udid" \
    -derivedDataPath "$derived" \
    -resultBundlePath "$results/$action.xcresult" \
    -skipPackagePluginValidation \
    -skipMacroValidation \
    CODE_SIGN_IDENTITY=- \
    CODE_SIGNING_ALLOWED=YES \
    CODE_SIGNING_REQUIRED=NO >"$log" 2>&1; then
    echo "xcodebuild-ios: xcodebuild $action passed"
    return 0
  fi
  echo "xcodebuild-ios: xcodebuild $action FAILED; the last $log_tail_lines lines of $log:" >&2
  tail -n "$log_tail_lines" "$log" >&2
  return 1
}

export_screens() {
  local bundle=$results/test.xcresult out=$results/screens
  [ -d "$bundle" ] || { echo "xcodebuild-ios: no test result bundle, so there are no screen captures"; return 0; }
  mkdir -p "$out"
  if ! xcrun xcresulttool export attachments --path "$bundle" --output-path "$out" >"$results/export.log" 2>&1; then
    echo "xcodebuild-ios: exporting the screen captures FAILED:" >&2
    tail -n "$log_tail_lines" "$results/export.log" >&2
    return 1
  fi
  local count
  count=$(find "$out" -type f \( -name '*.png' -o -name '*.jpg' -o -name '*.jpeg' -o -name '*.heic' \) | wc -l | tr -d ' ')
  if [ "$count" = 0 ]; then
    echo "xcodebuild-ios: the tests attached no screen captures (AltuneUITests should attach one per screen), so $out holds none" >&2
    return 1
  else
    echo "xcodebuild-ios: exported $count screen captures to $out"
  fi
}

warm_simulator() {
  local log=$derived/boot.log
  echo "xcodebuild-ios: booting simulator $udid and waiting until it is ready"
  if xcrun simctl bootstatus "$udid" -b >"$log" 2>&1; then return 0; fi
  echo "xcodebuild-ios: the simulator did not finish booting; the last $log_tail_lines lines of $log:" >&2
  tail -n "$log_tail_lines" "$log" >&2
  return 1
}

rc=0
run_action build || exit 1
warm_simulator || exit 1
run_action test || rc=1
export_screens || rc=1
[ "$rc" = 0 ] || exit 1
echo "xcodebuild-ios: the Altune app builds and its tests pass on simulator $udid"
