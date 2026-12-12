#!/usr/bin/env bash
set -euo pipefail

usage="usage: xcodebuild.sh [--shard K/N]   run from the repo root on a Mac (the GitHub macos-26 runner, or a developer Mac): xcodebuild build-for-testing, then test-without-building, of the Altune scheme on the newest iOS simulator that has an iPhone, ad-hoc signed (no certificate or team; the simulator Keychain needs the entitlements an ad-hoc signature carries); the simulator boots after the build and the tests wait for it (booting during the build made the 3-core runner's build 2 to 5 times slower); with no --shard the run covers every test, and --shard K/N (1 <= K <= N) covers one of N parts that together cover every test: shard 1 runs all of AltuneTests, and the UI tests (the XCTest methods of AltuneUITests) are dealt out one by one, the last shard also taking every UI test that no other shard names, so a test the script cannot see still runs; the test run's .xcresult attachments (the AltuneTests screen captures, which render each screen in the hosted test process, not by launching the app) are exported to DerivedData/Results/screens/shard-K-of-N even when the tests fail, and a run that includes AltuneTests but exports no captures fails, so the screens cannot silently stop being produced; any failure prints the end of the log and exits 1, and a missing Xcode or simulator fails too, so the PR check goes red instead of passing without running"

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

root=$(CDPATH='' cd -- "$(dirname "$0")/../../.." >/dev/null 2>&1 && git rev-parse --show-toplevel 2>/dev/null) \
  || { echo "xcodebuild-ios: no git checkout was found above $(dirname "$0"), so nothing was built" >&2; exit 2; }
cd "$root"
. "$root/apps/ios/scripts/app.pin"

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

shard_filters() {
  [ "$shards" -gt 1 ] || return 0
  local i=0 owner t
  [ "$shard" = 1 ] && echo "-only-testing:$unit_target"
  while IFS= read -r t; do
    [ -n "$t" ] || continue
    owner=$(( i % shards + 1 ))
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
captures_expected=1
if [ "$shards" -gt 1 ]; then
  [ "${#filters[@]}" -gt 0 ] \
    || { echo "xcodebuild-ios: shard $shard/$shards has no tests to run (there are too few UI tests for $shards shards); use fewer shards" >&2; exit 1; }
  [ "$shard" = 1 ] || captures_expected=0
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

name_screens() {
  local out=$1 file name target rows
  command -v jq >/dev/null 2>&1 || { echo "xcodebuild-ios: jq is not installed, so the exported captures cannot be named after their screens" >&2; return 1; }
  rows=$(jq -r '.[].attachments[] | [.exportedFileName, (.suggestedHumanReadableName | sub("(_[0-9]+_[0-9A-Fa-f-]{36})?\\.[A-Za-z]+$"; ""))] | @tsv' "$out/manifest.json") \
    || { echo "xcodebuild-ios: $out/manifest.json is not the manifest xcresulttool writes, so the exported captures cannot be named after their screens" >&2; return 1; }
  while IFS=$'\t' read -r file name; do
    [ -n "$file" ] || continue
    target=$out/$name.${file##*.}
    [ ! -e "$target" ] || { echo "xcodebuild-ios: two captures are named $name, so one would overwrite the other" >&2; return 1; }
    mv "$out/$file" "$target" || { echo "xcodebuild-ios: the manifest lists $file, which was not exported, so it cannot be named $name" >&2; return 1; }
  done <<<"$rows"
}

export_screens() {
  local bundle=$results/test-without-building.xcresult out=$screens
  [ -d "$bundle" ] || { echo "xcodebuild-ios: no test result bundle, so there are no screen captures"; return 0; }
  if ! xcrun xcresulttool export attachments --path "$bundle" --output-path "$out" >"$results/export.log" 2>&1; then
    echo "xcodebuild-ios: exporting the screen captures FAILED:" >&2
    tail -n "$log_tail_lines" "$results/export.log" >&2
    return 1
  fi
  if [ -f "$out/manifest.json" ]; then
    name_screens "$out" || return 1
  fi
  local count
  count=$(find "$out" -type f \( -name '*.png' -o -name '*.jpg' -o -name '*.jpeg' -o -name '*.heic' \) | wc -l | tr -d ' ')
  if [ "$count" = 0 ]; then
    [ "$captures_expected" = 0 ] && { echo "xcodebuild-ios: this shard does not run $unit_target, which attaches the screen captures, so it has none"; return 0; }
    echo "xcodebuild-ios: the tests attached no screen captures ($unit_target should attach one per screen), so $out holds none" >&2
    return 1
  else
    echo "xcodebuild-ios: exported $count screen captures to $out"
  fi
}

boot_log=$derived/boot.log boot_pid="" boot_started=0

start_simulator_boot() {
  boot_started=$SECONDS
  echo "xcodebuild-ios: booting simulator $udid in the background while the app builds"
  xcrun simctl bootstatus "$udid" -b >"$boot_log" 2>&1 &
  boot_pid=$!
  trap '[ -z "$boot_pid" ] || kill "$boot_pid" 2>/dev/null || true' EXIT
}

wait_for_simulator() {
  local waited=$SECONDS
  if wait "$boot_pid"; then
    boot_pid=""
    echo "xcodebuild-ios: the simulator was ready $((SECONDS - boot_started))s after the boot started (the build waited $((SECONDS - waited))s for it)"
    return 0
  fi
  boot_pid=""
  echo "xcodebuild-ios: the simulator did not finish booting; the last $log_tail_lines lines of $boot_log:" >&2
  tail -n "$log_tail_lines" "$boot_log" >&2
  return 1
}

rc=0
timing_summary() {
  bash "$root/$swift_app_dir/scripts/timing-summary.sh" "$1" "$derived/$2.log" \
    || echo "xcodebuild-ios: warning: no $1 timing summary (the run itself is not affected)" >&2
}

start_simulator_boot
run_action build-for-testing -showBuildTimingSummary || exit 1
timing_summary build build-for-testing
wait_for_simulator || exit 1
run_action test-without-building ${filters[@]+"${filters[@]}"} || rc=1
timing_summary test test-without-building
export_screens || rc=1
[ "$rc" = 0 ] || exit 1
echo "xcodebuild-ios: the Altune app builds and its tests pass on simulator $udid ($shard_name, ${SECONDS}s)"
