#!/usr/bin/env bash
set -euo pipefail

usage="usage: xcodebuild-ios.sh [--shard K/N]   run from the repo root on a Mac (the GitHub macos-26 runner, or a developer Mac): xcodebuild build-for-testing, then test-without-building, of the Altune scheme on the newest iOS simulator that has an iPhone, ad-hoc signed (no certificate or team; the simulator Keychain needs the entitlements an ad-hoc signature carries) and with package plugins allowed; the simulator boots while the build runs and the tests wait for it; with no --shard the run covers every test, and --shard K/N (1 <= K <= N) covers one of N parts that together cover every test: shard 1 runs all of AltuneTests, and the UI tests (the XCTest methods of AltuneUITests) are dealt out one by one, the last shard also taking every UI test that no other shard names, so a test the script cannot see still runs; the test run's .xcresult attachments (AltuneUITests screen captures) are exported to DerivedData/Results/screens/shard-K-of-N even when the tests fail, and a shard that runs UI tests but exports no captures fails, so the screens cannot silently stop being produced; any failure prints the end of the log and exits 1, and a missing Xcode or simulator fails too, so the PR check goes red instead of passing without running"

shard=1 shards=1
case $# in
  0) ;;
  2)
    if [ "$1" != --shard ] || ! [[ "$2" =~ ^([1-9][0-9]*)/([1-9][0-9]*)$ ]] || [ "${BASH_REMATCH[1]}" -gt "${BASH_REMATCH[2]}" ]; then
      echo "$usage" >&2
      exit 2
    fi
    shard=${BASH_REMATCH[1]} shards=${BASH_REMATCH[2]}
    ;;
  *) echo "$usage" >&2; exit 2 ;;
esac

root=$(CDPATH='' cd -- "$(dirname "$0")/../.." >/dev/null 2>&1 && git rev-parse --show-toplevel 2>/dev/null) \
  || { echo "xcodebuild-ios: no git checkout was found above $(dirname "$0"), so nothing was built" >&2; exit 2; }
cd "$root"
. "$root/scripts/check/swift-app.pin"

project=$swift_app_dir/Altune.xcodeproj
scheme=Altune
unit_target=AltuneTests
ui_target=AltuneUITests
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

# One "Class/testMethod" per line for every XCTest method under AltuneUITests, in a fixed order.
list_ui_tests() {
  local dir=$root/$swift_app_dir/$ui_target
  [ -d "$dir" ] || return 0
  find "$dir" -name '*.swift' | sort | while IFS= read -r file; do
    awk '
      /^[[:space:]]*(@[A-Za-z]+[[:space:]]+)*(final[[:space:]]+)?class[[:space:]]+[A-Za-z0-9_]+/ {
        line = $0
        sub(/^.*class[[:space:]]+/, "", line)
        sub(/[^A-Za-z0-9_].*$/, "", line)
        cls = line
      }
      cls != "" && match($0, /func[[:space:]]+test[A-Za-z0-9_]*\(\)/) {
        name = substr($0, RSTART, RLENGTH)
        sub(/^func[[:space:]]+/, "", name)
        sub(/\(\)$/, "", name)
        print cls "/" name
      }
    ' "$file"
  done
}

# One xcodebuild test filter per line for this shard; nothing when the run is not split.
shard_filters() {
  [ "$shards" -gt 1 ] || return 0
  local i=0 owner t
  [ "$shard" = 1 ] && echo "-only-testing:$unit_target"
  while IFS= read -r t; do
    [ -n "$t" ] || continue
    # shard 1 holds AltuneTests, so the UI tests are dealt out starting at shard 2
    owner=$(( (i + 1) % shards + 1 ))
    if [ "$shard" != "$shards" ] && [ "$owner" = "$shard" ]; then echo "-only-testing:$ui_target/$t"; fi
    if [ "$shard" = "$shards" ] && [ "$owner" != "$shard" ]; then echo "-skip-testing:$ui_target/$t"; fi
    i=$((i + 1))
  done <<<"$(list_ui_tests)"
  [ "$shard" != "$shards" ] || echo "-only-testing:$ui_target"
}

udid=$(newest_iphone_udid)
[ -n "$udid" ] \
  || { echo "xcodebuild-ios: no iPhone simulator is available on this runner (xcrun simctl list devices available), so the iOS app was not built" >&2; exit 1; }

filters=()
while IFS= read -r f; do filters+=("$f"); done < <(shard_filters)
runs_ui=1
if [ "$shards" -gt 1 ]; then
  [ "${#filters[@]}" -gt 0 ] \
    || { echo "xcodebuild-ios: shard $shard/$shards has no tests to run (there are too few UI tests for $shards shards); use fewer shards" >&2; exit 1; }
  case " ${filters[*]} " in *" -only-testing:$ui_target"*) ;; *) runs_ui=0 ;; esac
fi

shard_name=shard-$shard-of-$shards
screens=$results/screens/$shard_name
rm -rf "$results"
mkdir -p "$derived" "$results" "$screens"
echo "xcodebuild-ios: $(xcodebuild -version | tr '\n' ' ')on simulator $udid, $shard_name, ${#filters[@]} test filters"

run_action() {
  local action=$1 log=$derived/$1.log
  shift
  local started=$SECONDS
  echo "xcodebuild-ios: xcodebuild $action"
  if xcodebuild "$action" \
    -project "$project" \
    -scheme "$scheme" \
    -destination "id=$udid" \
    -derivedDataPath "$derived" \
    -resultBundlePath "$results/$action.xcresult" \
    -skipPackagePluginValidation \
    -skipMacroValidation \
    ${1+"$@"} \
    CODE_SIGN_IDENTITY=- \
    CODE_SIGNING_ALLOWED=YES \
    CODE_SIGNING_REQUIRED=NO >"$log" 2>&1; then
    echo "xcodebuild-ios: xcodebuild $action passed in $((SECONDS - started))s"
    return 0
  fi
  echo "xcodebuild-ios: xcodebuild $action FAILED after $((SECONDS - started))s; the last $log_tail_lines lines of $log:" >&2
  tail -n "$log_tail_lines" "$log" >&2
  return 1
}

export_screens() {
  local bundle=$results/test-without-building.xcresult out=$screens
  [ -d "$bundle" ] || { echo "xcodebuild-ios: no test result bundle, so there are no screen captures"; return 0; }
  if ! xcrun xcresulttool export attachments --path "$bundle" --output-path "$out" >"$results/export.log" 2>&1; then
    echo "xcodebuild-ios: exporting the screen captures FAILED:" >&2
    tail -n "$log_tail_lines" "$results/export.log" >&2
    return 1
  fi
  local count
  count=$(find "$out" -type f \( -name '*.png' -o -name '*.jpg' -o -name '*.jpeg' -o -name '*.heic' \) | wc -l | tr -d ' ')
  if [ "$count" = 0 ]; then
    [ "$runs_ui" = 0 ] && { echo "xcodebuild-ios: this shard runs no UI tests, so it has no screen captures"; return 0; }
    echo "xcodebuild-ios: the tests attached no screen captures (AltuneUITests should attach one per screen), so $out holds none" >&2
    return 1
  else
    echo "xcodebuild-ios: exported $count screen captures to $out"
  fi
}

# Boots the simulator if it is shut down and returns once it is ready to run tests.
warm_simulator() {
  local log=$derived/boot.log started=$SECONDS
  echo "xcodebuild-ios: booting simulator $udid and waiting until it is ready"
  if xcrun simctl bootstatus "$udid" -b >"$log" 2>&1; then
    echo "xcodebuild-ios: the simulator was ready after $((SECONDS - started))s"
    return 0
  fi
  echo "xcodebuild-ios: the simulator did not finish booting; the last $log_tail_lines lines of $log:" >&2
  tail -n "$log_tail_lines" "$log" >&2
  return 1
}

rc=0
warm_simulator &
boot_pid=$!
run_action build-for-testing || { kill "$boot_pid" 2>/dev/null || true; exit 1; }
wait "$boot_pid" || exit 1
run_action test-without-building ${filters[@]+"${filters[@]}"} || rc=1
export_screens || rc=1
[ "$rc" = 0 ] || exit 1
echo "xcodebuild-ios: the Altune app builds and its tests pass on simulator $udid ($shard_name, ${SECONDS}s)"
