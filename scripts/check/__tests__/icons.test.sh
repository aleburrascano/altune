#!/usr/bin/env bash
cd "$(dirname "$0")/../../.." || exit 1
real=$PWD
check=$real/scripts/check/checks/icons.sh
fail=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

swift=apps/ios/AltuneKit/Sources/AltuneIcons/Icon.swift
source_file=packages/icons/icons.json

fresh_copy() {
  local copy=$work/$1
  mkdir -p "$copy/$(dirname "$swift")" "$copy/packages"
  cp "$real/$swift" "$copy/$swift"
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
expect 0 "the committed enum matches icons.json"
expect_out "1 output matches icons.json"

copy=$(fresh_copy drift)
printf '%s\n' 'drift' >>"$copy/$swift"
run_check "$copy"
expect 1 "a hand-edited enum fails the check"
expect_out "$swift is stale"
expect_out "npm run build"

copy=$(fresh_copy missing)
rm "$copy/$swift"
run_check "$copy"
expect 1 "a missing enum fails the check"
expect_out "$swift is stale"

copy=$(fresh_copy source-changed)
printf '{ "play": { "ios": "play.fill" } }\n' >"$copy/$source_file"
run_check "$copy"
expect 1 "icons.json changed without regenerating fails the check"
expect_out "$swift is stale"

copy=$(fresh_copy bad-icon)
printf '{ "repeat": { "ios": "repeat" } }\n' >"$copy/$source_file"
run_check "$copy"
expect 1 "an icon named like a Swift keyword fails loudly"
expect_out 'icon "repeat" is a Swift keyword'

[ $fail = 0 ] && echo "icons.test.sh: all cases pass"
exit $fail
