#!/usr/bin/env bash
cd "$(dirname "$0")/../../../.." || exit 1
real=$PWD
check=$real/packages/icons/checks/check.sh
fail=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

swift=apps/ios/AltuneKit/Sources/AltuneIcons/Icon.swift
web=apps/web/src/generated/icons.ts
source_file=packages/icons/icons.json

fresh_copy() {
  local copy=$work/$1
  mkdir -p "$copy/scripts/check"
  cp "$real/scripts/check/lib.sh" "$copy/scripts/check/lib.sh"
  mkdir -p "$copy/$(dirname "$swift")" "$copy/$(dirname "$web")" "$copy/packages"
  cp "$real/$swift" "$copy/$swift"
  cp "$real/$web" "$copy/$web"
  cp -r "$real/packages/icons" "$copy/packages/icons"
  echo "$copy"
}

OUT=""; CODE=0
run_check() {
  OUT=$(cd "$1" && CHECK_ROOT=$1 bash "$check" 2>&1); CODE=$?
}
expect() {
  [ "$CODE" = "$1" ] || { echo "FAIL want exit $1 got $CODE: $2"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}
expect_out() {
  grep -qF -- "$1" <<<"$OUT" || { echo "FAIL output should mention '$1'"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}

copy=$(fresh_copy clean)
run_check "$copy"
expect 0 "the committed outputs match icons.json"
expect_out "2 outputs match icons.json"

for output in $swift $web; do
  copy=$(fresh_copy "drift-$(basename "$output")")
  printf '%s\n' 'drift' >>"$copy/$output"
  run_check "$copy"
  expect 1 "a hand-edited $output fails the check"
  expect_out "$output is stale"
  expect_out "npm run build"
done

copy=$(fresh_copy missing)
rm "$copy/$web"
run_check "$copy"
expect 1 "a missing output fails the check"
expect_out "$web is stale"

copy=$(fresh_copy source-changed)
sed -i 's/"ios": "play.fill"/"ios": "play"/' "$copy/$source_file"
run_check "$copy"
expect 1 "icons.json changed without regenerating fails the check"
expect_out "$swift is stale"

copy=$(fresh_copy svg-changed)
printf '%s\n' '<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M1 1" /></svg>' >"$copy/packages/icons/svg/play.svg"
run_check "$copy"
expect 1 "an svg changed without regenerating fails the check"
expect_out "$web is stale"

copy=$(fresh_copy no-web-glyph)
sed -i 's/"ios": "play.fill", "svg": "play.svg"/"ios": "play.fill"/' "$copy/$source_file"
run_check "$copy"
expect 1 "an icon with no svg fails the check"
expect_out 'icon "play" needs an "svg" file name'

copy=$(fresh_copy no-ios-glyph)
sed -i 's/"ios": "play.fill", "svg"/"svg"/' "$copy/$source_file"
run_check "$copy"
expect 1 "an icon with no iOS symbol fails the check"
expect_out 'icon "play" needs an "ios" SF Symbol name'

copy=$(fresh_copy svg-missing)
rm "$copy/packages/icons/svg/play.svg"
run_check "$copy"
expect 1 "an icon naming an svg that is not committed fails the check"
expect_out 'icon "play" names packages/icons/svg/play.svg, which does not exist'

copy=$(fresh_copy svg-unused)
cp "$copy/packages/icons/svg/play.svg" "$copy/packages/icons/svg/stop.svg"
run_check "$copy"
expect 1 "an svg that no icon uses fails the check"
expect_out 'packages/icons/svg/stop.svg is used by no icon'

copy=$(fresh_copy no-licence)
rm "$copy/packages/icons/LICENSE"
run_check "$copy"
expect 1 "the svg files without the Lucide licence fail the check"
expect_out 'packages/icons/LICENSE is missing'

copy=$(fresh_copy bad-icon)
sed -i 's/^  "play":/  "repeat":/' "$copy/$source_file"
run_check "$copy"
expect 1 "an icon named like a Swift keyword fails loudly"
expect_out 'icon "repeat" is a Swift keyword'

[ $fail = 0 ] && echo "icons check.test.sh: all cases pass"
exit $fail
