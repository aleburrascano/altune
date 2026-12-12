#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
script=$PWD/raw-button.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

failed() { echo "FAIL $1"; fail=1; }

repo=$work/repo
app=$repo/apps/ios
mkdir -p "$app/Altune/Actions" "$app/Altune/Screens" "$app/scripts" "$app/AltuneKit/Sources/Kit"
cp "$PWD/app.pin" "$app/scripts/"
printf 'struct ActionButton { let body = Button(role: nil) {} }\n' >"$app/Altune/Actions/ActionButton.swift"
printf 'struct Clean { let a = ActionButton(.go) {}; let b = IconButton(action: x); let c = PlayerIconButton(a: 1); let d = JourneyActionButton(begin: b) {} }\n' >"$app/Altune/Screens/Clean.swift"
printf 'let style = PillButtonStyle(kind: .primary)\nlet other = Self.Button\n' >"$app/Altune/Screens/Style.swift"
git -C "$repo" init -q
git -C "$repo" add -- .

run() { OUT=$(bash "$script" "$repo" 2>&1); CODE=$?; }
expect() { [ "$CODE" = "$1" ] || failed "want exit $1 got $CODE: $2: $OUT"; }
expect_out() { grep -qF -- "$1" <<<"$OUT" || failed "output should mention '$1': $OUT"; }

run
expect 0 "a tree with no raw control passes, and the wrapper itself is not flagged"
expect_out "no raw Button"

printf 'struct Raw { var body: some View { Button("x") {} } }\n' >"$app/Altune/Screens/Raw.swift"
git -C "$repo" add -- .
run
expect 1 "a Button( fails"
expect_out "apps/ios/Altune/Screens/Raw.swift:1"

printf 'struct Raw { var body: some View { Button { go() } label: { Text("x") } } }\n' >"$app/Altune/Screens/Raw.swift"
git -C "$repo" add -- .
run
expect 1 "a Button { fails"

printf 'struct Raw { var body: some View { Text("x").onTapGesture { go() } } }\n' >"$app/Altune/Screens/Raw.swift"
git -C "$repo" add -- .
run
expect 1 "an onTapGesture fails"
expect_out "1 raw control"

printf 'struct Raw { var body: some View { Button(role: .cancel) {} } }\n' >"$app/AltuneKit/Sources/Kit/Raw.swift"
rm "$app/Altune/Screens/Raw.swift"
git -C "$repo" add -A -- .
run
expect 1 "a Button in AltuneKit fails too"

rm "$app/AltuneKit/Sources/Kit/Raw.swift"
git -C "$repo" add -A -- .
run
expect 0 "removing the raw control passes again"

printf 'struct Late { var body: some View { Button {} label: {} } }\n' >"$app/Altune/Screens/Late.swift"
run
expect 0 "an untracked file is not read, the commit hook sees it once staged"

rm -rf "$repo/apps/ios/Altune" "$repo/apps/ios/AltuneKit"
git -C "$repo" add -A -- .
run
expect 2 "a tree with no Swift file is an error, not a pass"

OUT=$(bash "$script" "$work" 2>&1); CODE=$?
expect 2 "a folder that is not a checkout is an error"

[ "$fail" = 0 ] && echo "raw-button tests passed"
exit "$fail"
