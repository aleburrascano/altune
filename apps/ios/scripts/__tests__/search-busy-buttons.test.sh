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
        ActionButton(Strings.CheckAgain.action, action: .check, perform: checkAgain)
            .disabled(view.isLoading)
        ErrorNotice(message: failure, onRetry: { Task { await model.reload() } }, retryAction: .retry)
        ErrorNotice(message: failure, onRetry: { Task { await model.retryTracks() } }, retryAction: .retry)
        DetailScaffold(
            onRetry: retry
        )
        ListSection(
            onRetry: {
                Task { await model.tracks?.load() }
            },
            retryAction: .retry
        )
    }

    private func checkAgain() {
        Task { await model.checkAgain() }
    }

    private func retry() {
        Task { await model.retryLoad() }
    }
}
SWIFT
cat >"$app/Altune/Screens/Search/Notice.swift" <<'SWIFT'
struct Notice: View {
    var onRetry: (@MainActor () -> Void)?
    let action: () -> Void
    init(onRetry: @escaping @MainActor () -> Void) {}
    var body: some View {
        ActionButton(Strings.Retry.action, action: .retry, perform: onRetry)
        ActionButton(name, perform: action) { label }
        Inner(onRetry: onRetry)
    }
}
SWIFT
run
expect 0 "a working button with .disabled(, a button that only shows something, a retry that shows loading and a forwarded closure pass"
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

bad() { printf '%s\n' "$1" >"$DIR/Bad.swift"; run; expect 1 "$2"; expect_out "Bad.swift:$3"; expect_out "$4"; rm "$DIR/Bad.swift"; }
bad "$(printf '%s\n' 'struct Bad: View {' '    var body: some View {' '        ActionButton(.clear) { Task { await model.clear() } }' '            .disabled(false)' '    }' '}')" "a button disabled with false fails" 3 "ActionButton"
bad "$(printf '%s\n' 'struct Bad: View {' '    var body: some View {' '        ActionButton(Strings.Check.action, action: .check, perform: checkAgain)' '    }' '}')" "a button whose action is a name the file does not define fails" 3 "ActionButton"
bad "$(printf '%s\n' 'struct Bad: View {' '    var body: some View {' '        ActionButton(Strings.Check.action, action: .check, perform: checkAgain)' '    }' '    private func checkAgain() {' '        Task { await model.checkAgain() }' '    }' '}')" "a button whose named action starts work fails" 3 "ActionButton"
bad "$(printf '%s\n' 'struct Bad: View {' '    var body: some View {' '        Section(onRetry: { Task { await model.tracks?.refresh() } })' '    }' '}')" "a retry that shows no loading fails" 3 "a retry that shows no loading"
bad "$(printf '%s\n' 'struct Bad: View {' '    var body: some View {' '        Section(onRetry: { Task { await model.refreshTracks() } })' '    }' '}')" "a list refresh that is not a retry fails" 3 "a retry that shows no loading"
bad "$(printf '%s\n' 'struct Bad: View {' '    var body: some View {' '        Section(onRetry: { Task { await model.retrying() } })' '    }' '}')" "a name that only starts with retry fails" 3 "a retry that shows no loading"
bad "$(printf '%s\n' 'struct Bad: View {' '    var body: some View {' '        Section(' '            onRetry: {' '                Task { await model.refresh() }' '            }' '        )' '    }' '}')" "a retry over lines that shows no loading fails" 4 "a retry that shows no loading"
bad "$(printf '%s\n' 'struct Bad: View {' '    var body: some View {' '        Scaffold(onRetry: retry)' '    }' '    private func retry() {' '        Task { await model.refresh() }' '    }' '}')" "a retry function that shows no loading fails" 3 "a retry that shows no loading"
bad "$(printf '%s\n' 'struct Bad: View {' '    var body: some View {' '        Scaffold(onRetry: retry)' '    }' '}')" "a retry by a name the file does not define fails" 3 "a retry passed by a name"

cat >"$app/Altune/Screens/Components/Bad.swift" <<'SWIFT'
struct Bad: View {
    var body: some View {
        JourneyActionButton(begin: { _ in }, perform: { SaveTaps.add(hit, journey: $0) }, label: { label })
    }
}
SWIFT
rm -f "$DIR/Bad.swift"
run
expect 1 "a component that starts a save with no .disabled( fails too"
expect_out "Components/Bad.swift:3"
rm -rf "$app/Altune/Screens/Components"

FAV="$app/Altune/Screens/Favorites"
mkdir -p "$FAV"
cat >"$FAV/Rows.swift" <<'SWIFT'
struct Rows: View {
    var body: some View {
        Row(
            isRemoving: model.isRemoving(entry),
            onOpen: { onOpen(entry.opening) },
            onRemove: { Task { await model.remove(entry) } }
        )
        Notice(onRetry: { Task { await model.load() } })
    }
}

struct Row: View {
    let isRemoving: Bool
    let onOpen: @MainActor () -> Void
    let onRemove: @MainActor () -> Void

    var body: some View {
        ActionButton(.favoritesItemOpen, perform: onOpen) { label }
        IconButton(
            name: .favoritesItemRemove,
            isActive: true,
            action: onRemove
        )
        .disabled(isRemoving)
    }
}
SWIFT
run
expect 0 "a favourites remove button disabled while it runs passes, and an open button filled with no work passes"
expect_out "disabled while it runs"

python3 -I - "$FAV/Rows.swift" <<'PY'
import sys
path = sys.argv[1]
text = open(path).read().replace("        .disabled(isRemoving)\n", "")
open(path, "w").write(text)
PY
run
expect 1 "a favourites remove button whose filled action starts work, with no .disabled(, fails"
expect_out "Favorites/Rows.swift:19"
grep -q "Rows.swift:18" <<<"$OUT" && failed "an open button filled with no work should pass: $OUT"
rm -rf "$FAV"

rm -rf "$DIR"
run
expect 2 "a tree with no file to check is an error, not a pass"

OUT=$(bash "$script" "$work" 2>&1); CODE=$?
expect 2 "a folder that is not a checkout is an error"

[ "$fail" = 0 ] && echo "search-busy-buttons tests passed"
exit "$fail"
