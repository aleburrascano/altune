#!/usr/bin/env bash
cd "$(dirname "$0")/../../../.." || exit 1
real=$PWD
check=$real/packages/design-tokens/checks/check.sh
fail=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

[ -d "$real/packages/design-tokens/node_modules" ] || { echo "FAIL packages/design-tokens has no node_modules; run bash scripts/runner/worktree-deps.sh packages/design-tokens"; exit 1; }

css=apps/web/src/generated/tokens.css
ts=apps/expo/src/shared/ui/core/theme/tokens.generated.ts
swift=packages/design-tokens/generated/swift/Tokens.swift

fresh_copy() {
  local copy=$work/$1
  mkdir -p "$copy/scripts/check"
  cp "$real/scripts/check/lib.sh" "$copy/scripts/check/lib.sh"
  mkdir -p "$copy/packages" "$copy/apps/web/src" "$copy/apps/expo/src/shared/ui/core/theme"
  for file in $css $ts $swift; do
    mkdir -p "$copy/$(dirname "$file")"
    cp "$real/$file" "$copy/$file"
  done
  for entry in package.json build.mjs src tokens fonts __tests__; do
    cp -r "$real/packages/design-tokens/$entry" "$copy/packages/design-tokens/$entry"
  done
  ln -s "$real/packages/design-tokens/node_modules" "$copy/packages/design-tokens/node_modules"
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
expect 0 "committed outputs match the tokens"
expect_out "3 outputs match the tokens"

for output in $css $ts $swift; do
  copy=$(fresh_copy "drift-$(basename "$output")")
  printf '%s\n' 'drift' >>"$copy/$output"
  run_check "$copy"
  expect 1 "a hand-edited $output fails the check"
  expect_out "$output is stale"
  expect_out "npm run build"
done

copy=$(fresh_copy missing)
rm "$copy/$ts"
run_check "$copy"
expect 1 "a missing output fails the check"
expect_out "$ts is stale"

copy=$(fresh_copy token-changed)
sed 's/"value": 12, "unit": "px"/"value": 13, "unit": "px"/' "$real/packages/design-tokens/tokens/dimension.json" >"$copy/packages/design-tokens/tokens/dimension.json"
run_check "$copy"
expect 1 "a token changed without regenerating fails the check"
expect_out "$css"

copy=$(fresh_copy bad-token)
sed 's/"unit": "px"/"unit": "rem"/' "$real/packages/design-tokens/tokens/dimension.json" >"$copy/packages/design-tokens/tokens/dimension.json"
run_check "$copy"
expect 1 "an unsupported unit fails loudly"
expect_out 'unit "rem" is not supported'

[ $fail = 0 ] && echo "design-tokens check.test.sh: all cases pass"
exit $fail
