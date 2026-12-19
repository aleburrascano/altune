#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
script=$PWD/search-busy-buttons.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

failed() { echo "FAIL $1"; fail=1; }

repo=$work/repo
app=$repo/apps/ios
DIR="$app/Altune/Screens/Search"
mkdir -p "$app/scripts" "$DIR"
cp "$PWD/app.pin" "$app/scripts/"
git -C "$repo" init -q

run() { git -C "$repo" add -A -- .; OUT=$(bash "$script" "$repo" 2>&1); CODE=$?; }
expect() { [ "$CODE" = "$1" ] || failed "want exit $1 got $CODE: $2: $OUT"; }
expect_out() { grep -qF -- "$1" <<<"$OUT" || failed "output should mention '$1': $OUT"; }

mkdir -p "$app/Altune/Screens/Components"
cat >"$DIR/Clean.swift" <<'SWIFT'
struct Clean: View {
    var body: some View {
        ActionButton(.saveAll) {
            Task { await model.saveAll() }
        }
        .buttonStyle(PillButtonStyle(kind: .secondary))
        .disabled(!model.canSaveAll)
        ActionButton(.open) { showing = true }
        IconButton(name: .fav, icon: icon, label: label, isActive: on) {
            Task { await actions.toggle(hit) }
        }
        .disabled(!row.isEnabled)
    }
}
SWIFT
run
expect 0 "a working button with .disabled( and a button that only shows something pass"
expect_out "disabled while it runs"

cat >"$DIR/Bad.swift" <<'SWIFT'
struct Bad: View {
    var body: some View {
        ActionButton(
            Strings.Clear.action, action: .clear,
            perform: { Task { await model.clear() } }
        )
        .buttonStyle(PillButtonStyle(kind: .secondary))
    }
}
SWIFT
run
expect 1 "a working button with no .disabled( fails"
expect_out "Bad.swift:3"

cat >"$app/Altune/Screens/Components/Bad.swift" <<'SWIFT'
struct Bad: View {
    var body: some View {
        JourneyActionButton(begin: { _ in }, perform: { SaveTaps.add(hit, journey: $0) }, label: { label })
    }
}
SWIFT
rm "$DIR/Bad.swift"
run
expect 1 "a component that starts a save with no .disabled( fails too"
expect_out "Components/Bad.swift:3"
rm -rf "$app/Altune/Screens/Components"

rm -rf "$DIR"
run
expect 2 "a tree with no file to check is an error, not a pass"

OUT=$(bash "$script" "$work" 2>&1); CODE=$?
expect 2 "a folder that is not a checkout is an error"

[ "$fail" = 0 ] && echo "search-busy-buttons tests passed"
exit "$fail"
