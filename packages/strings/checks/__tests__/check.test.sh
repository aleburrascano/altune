#!/usr/bin/env bash
cd "$(dirname "$0")/../../../.." || exit 1
real=$PWD
check=$real/packages/strings/checks/check.sh
fail=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

web_out=apps/web/src/generated/strings.ts
ios_out=apps/ios/AltuneKit/Sources/AltuneStrings/Strings+Common.swift

fresh_copy() {
  local copy=$work/$1
  mkdir -p "$copy/scripts/check"
  cp "$real/scripts/check/lib.sh" "$copy/scripts/check/lib.sh"
  mkdir -p "$copy/packages" "$copy/apps/web" "$copy/apps/ios"
  cp -r "$real/packages/strings" "$copy/packages/strings"
  cp -r "$real/apps/web/src" "$copy/apps/web/src"
  cp -r "$real/apps/ios/Altune" "$copy/apps/ios/Altune"
  cp "$real/apps/ios/.swift-format" "$copy/apps/ios/.swift-format"
  mkdir -p "$copy/apps/ios/AltuneKit"
  cp -r "$real/apps/ios/AltuneKit/Sources" "$copy/apps/ios/AltuneKit/Sources"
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
expect 0 "committed outputs match the source and every key is used"
expect_out "the outputs match the source"
expect_out "keys are used as declared"

for output in $web_out $ios_out; do
  copy=$(fresh_copy "drift-$(basename "$output")")
  printf '%s\n' 'drift' >>"$copy/$output"
  run_check "$copy"
  expect 1 "a hand-edited $output fails the check"
  expect_out "$output is stale"
  expect_out "npm run build"
done

copy=$(fresh_copy missing)
rm "$copy/$ios_out"
run_check "$copy"
expect 1 "a missing output fails the check"
expect_out "$ios_out is stale"

copy=$(fresh_copy stray)
printf 'extension Strings {}\n' >"$copy/apps/ios/AltuneKit/Sources/AltuneStrings/Strings+Gone.swift"
run_check "$copy"
expect 1 "a Swift output no area owns fails the check"
expect_out "Strings+Gone.swift is stale"

copy=$(fresh_copy text-changed)
sed 's/"Cancel"/"Stop"/' "$real/packages/strings/en/common.json" >"$copy/packages/strings/en/common.json"
run_check "$copy"
expect 1 "a text changed without regenerating fails the check"
expect_out "$web_out"
expect_out "$ios_out"

copy=$(fresh_copy bad-key)
sed 's/"common.cancel.action"/"common.cancel.button"/' "$real/packages/strings/en/common.json" >"$copy/packages/strings/en/common.json"
run_check "$copy"
expect 1 "a key with an unknown role fails loudly"
expect_out 'the role "button"'

copy=$(fresh_copy unused)
sed 's/^}$/,"common.spare.action": "Spare"}/' "$real/packages/strings/en/common.json" >"$copy/packages/strings/en/common.json"
(cd "$copy/packages/strings" && node build.mjs >/dev/null)
run_check "$copy"
expect 1 "a key nothing uses fails the usage check"
expect_out "common.spare.action: unused"

[ $fail = 0 ] && echo "strings check.test.sh: all cases pass"
exit $fail
