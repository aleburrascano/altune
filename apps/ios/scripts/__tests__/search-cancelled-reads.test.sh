#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
script=$PWD/search-cancelled-reads.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

failed() { echo "FAIL $1"; fail=1; }

repo=$work/repo
app=$repo/apps/ios
DIR="$app/AltuneKit/Sources/AltuneSearch/Shell"
mkdir -p "$app/scripts" "$DIR"
cp "$PWD/app.pin" "$app/scripts/"
git -C "$repo" init -q

run() { git -C "$repo" add -A -- .; OUT=$(bash "$script" "$repo" 2>&1); CODE=$?; }
expect() { [ "$CODE" = "$1" ] || failed "want exit $1 got $CODE: $2: $OUT"; }
expect_out() { grep -qF -- "$1" <<<"$OUT" || failed "output should mention '$1': $OUT"; }

cat >"$DIR/Clean.swift" <<'SWIFT'
final class Clean {
    func read() async {
        do throws(RequestFailure) {
            state = .loaded(try await fetch())
        } catch {
            if state.reports(error) { report(error) }
            state = state.after(error)
        }
        guard !Task.isCancelled else { return }
        message = Strings.Search.Load.failed(reason: text)
        full = Strings.Search.Favorite.Full.failed
        guard failure.isReported else { return }
        let found = await lookUp(isCancelled: Task.isCancelled)
        if Task.isCancelled { leave(place) }
        if !Task.isCancelled { task = nil }
        return !Task.isCancelled
    }
}
SWIFT
run
expect 0 "a read that leaves its failure to the Core rule passes"
expect_out "goes through the Core rule"

plant() { printf '%s\n' "final class Bad { func f() { $1 } }" >"$DIR/Bad.swift"; run; expect 1 "$2"; expect_out "Bad.swift:1"; rm "$DIR/Bad.swift"; }
plant 'if failure == .cancelled { return }' "naming .cancelled fails"
plant 'state = .failed(error)' "building .failed( fails"
plant 'do { try a() } catch .cancelled { b() }' "catching one case fails"
plant 'state = Load.failed(error)' "building Load.failed( fails"
plant 'return RequestFailure.cancelled' "naming RequestFailure.cancelled fails"
plant 'if error.isCancelled { state = .loading } else { state = state.after(error) }' "an isCancelled branch on a failure fails"
plant 'guard !failure.isCancelled else { return }' "reading isCancelled on a failure fails"
plant 'if Task.isCancelled { state = before }' "restoring state on Task.isCancelled fails"
plant 'guard !Task.isCancelled else { asked = before; return }' "restoring state in the else of a guard on Task.isCancelled fails"
plant 'let gone = Task.isCancelled' "keeping Task.isCancelled in a local fails"
plant 'var gone: Bool = !Task.isCancelled' "keeping a negated Task.isCancelled in a typed var fails"
plant 'if failure?.reason == RequestFailure.offline.reason { return }' "comparing a failure's reason with a named case fails"
plant 'if reason != failure.reason { return }' "comparing against a failure's reason fails"
plant 'if (Task.isCancelled) { state = .loading }' "restoring state in a bracketed if on Task.isCancelled fails"
plant 'if !Task.isCancelled {} else { state = .loading }' "restoring state in the else of an if on !Task.isCancelled fails"
plant 'do { try await a() } catch is CancellationError { b() }' "catching CancellationError fails"
plant 'if String(describing: failure).contains(word) { return }' "judging a failure by its description fails"
plant 'let text = failure.localizedDescription' "judging a failure by its localized description fails"
plant 'if Task.isCancelled == false {} else { state = .loading }' "restoring state in the else of Task.isCancelled == false fails"
plant 'if Task.isCancelled == true { state = .loading }' "restoring state when Task.isCancelled == true fails"
plant 'await withTaskCancellationHandler { await run() } onCancel: { state = .loading }' "setting state in onCancel fails"

printf '%s\n' 'final class Bad {' '    func f() async {' '        await withTaskCancellationHandler {' '            await run()' '        } onCancel: {' '            Task { @MainActor in self.state = .loading }' '        }' '    }' '}' >"$DIR/Bad.swift"
run
expect 1 "setting state in an onCancel over several lines fails"
expect_out "Bad.swift:6"
rm "$DIR/Bad.swift"
printf '%s\n' 'final class Bad {' '    func f() async {' '        await withTaskCancellationHandler {' '            await run()' '        } onCancel: {' '            Task { @MainActor [weak self] in self?.line.removeAll() }' '        }' '    }' '}' >"$DIR/Bad.swift"
run
expect 1 "a mutating call in an onCancel over several lines fails"
expect_out "Bad.swift:6"
rm "$DIR/Bad.swift"
plant 'await withTaskCancellationHandler { await run() } onCancel: { waiters.append(place) }' "a mutating call in a one-line onCancel fails"
printf '%s\n' 'final class Bad {' '    func f() async {' '        await withTaskCancellationHandler {' '            await run()' '        } onCancel: {' '            Task { @MainActor [weak self] in self?.isReading.toggle() }' '        }' '    }' '}' >"$DIR/Bad.swift"
run
expect 1 "an onCancel that flips state by toggle() fails"
expect_out "Bad.swift:6"
rm "$DIR/Bad.swift"
printf '%s\n' 'final class Bad {' '    func f() async {' '        await withTaskCancellationHandler {' '            await run()' '        } onCancel: {' '            Task { @MainActor [weak self] in self?.forget() }' '        }' '    }' '}' >"$DIR/Bad.swift"
run
expect 1 "an onCancel that clears state through a method on self fails"
expect_out "Bad.swift:6"
rm "$DIR/Bad.swift"
printf '%s\n' 'final class Bad {' '    func f() async {' '        await withTaskCancellationHandler {' '            await run()' '        } onCancel: {' '            Task { @MainActor [weak self] in self?.waiters[place]?.resume(returning: false) }' '        }' '    }' '}' >"$DIR/Bad.swift"
run
expect 1 "an onCancel that sets state through a subscript fails"
expect_out "Bad.swift:6"
rm "$DIR/Bad.swift"
plant 'await withTaskCancellationHandler { await run() } onCancel: { forget() }' "a one-line onCancel that calls anything but cancel() fails"
plant 'await withTaskCancellationHandler { await run() } onCancel: forgetAll' "an onCancel handed a named function fails"
plant 'if Task.isCancelled { line.removeAll() }' "a mutating call when Task.isCancelled fails"
plant 'if Task.isCancelled { forgetAll() }' "a state reset by a method when Task.isCancelled fails"
plant 'guard !Task.isCancelled else { line.removeAll(); return }' "a mutating call in a guard's else on !Task.isCancelled fails"
printf '%s\n' 'final class Bad {' '    func f() async {' '        if Task.isCancelled {' '            line.removeAll()' '        }' '    }' '}' >"$DIR/Bad.swift"
run
expect 1 "a mutating call when Task.isCancelled over several lines fails"
expect_out "Bad.swift:4"
rm "$DIR/Bad.swift"
printf '%s\n' 'final class Bad {' '    func f() async {' '        guard !Task.isCancelled else {' '            line.removeAll()' '            return' '        }' '    }' '}' >"$DIR/Bad.swift"
run
expect 1 "a mutating call in a multi-line guard's else on !Task.isCancelled fails"
expect_out "Bad.swift:4"
rm "$DIR/Bad.swift"
plant 'await withTaskCancellationHandler(operation: { await run() }, onCancel: forgetAll)' "an onCancel handed a named function by label fails"
printf '%s\n' 'final class Bad {' '    func f() async {' '        await withTaskCancellationHandler {' '            await run()' '        } onCancel:' '        {' '            Task { @MainActor [weak self] in self?.isReading = false }' '        }' '    }' '}' >"$DIR/Bad.swift"
run
expect 1 "an onCancel whose brace is on the next line fails"
expect_out "Bad.swift:5"
rm "$DIR/Bad.swift"

printf '%s\n' 'final class Clean2 {' '    func f() async {' '        await withTaskCancellationHandler {' '            await run()' '        } onCancel: {' '            Task { @MainActor [weak self] in self?.leave(place) }' '        }' '    }' '}' >"$DIR/Clean2.swift"
run
expect 0 "an onCancel that only lets a waiter go passes"
rm "$DIR/Clean2.swift"
printf '%s\n' 'extension Task {' '    func finished() async -> Success {' '        await withTaskCancellationHandler {' '            await value' '        } onCancel: {' '            cancel()' '        }' '    }' '    func ended() async { await withTaskCancellationHandler { await value } onCancel: { cancel() } }' '}' >"$DIR/Clean2.swift"
run
expect 0 "an onCancel that only cancels its task passes"
rm "$DIR/Clean2.swift"
printf '%s\n' 'final class Clean2 {' '    func f() async {' '        if Task.isCancelled { leave(place) }' '        guard !Task.isCancelled else { return }' '        guard !Task.isCancelled else {' '            return' '        }' '    }' '}' >"$DIR/Clean2.swift"
run
expect 0 "a cancelled branch that only lets its waiter go or returns passes"
rm "$DIR/Clean2.swift"
printf '%s\n' 'final class Clean2 {' '    func f() async {' '        if Task.isCancelled {' '            leave(' '                place)' '        }' '    }' '}' >"$DIR/Clean2.swift"
run
expect 0 "a cancelled branch whose leave(place) is wrapped after its bracket passes"
rm "$DIR/Clean2.swift"

printf '%s\n' 'final class Bad {' '    func f() {' '        if Task.isCancelled {' '            state = before' '        }' '    }' '}' >"$DIR/Bad.swift"
run
expect 1 "restoring state on Task.isCancelled over several lines fails"
expect_out "Bad.swift:4"
rm "$DIR/Bad.swift"

printf '%s\n' 'final class Bad {' '    func f() {' '        if !Task.isCancelled {' '            task = nil' '        } else {' '            state = before' '        }' '    }' '}' >"$DIR/Bad.swift"
run
expect 1 "restoring state in the else of an if on !Task.isCancelled over several lines fails"
expect_out "Bad.swift:6"
grep -q "Bad.swift:4" <<<"$OUT" && failed "clearing a task when not cancelled should pass: $OUT"
rm "$DIR/Bad.swift"

printf '%s\n' 'final class Bad {' '    func f() {' '        guard !Task.isCancelled' '        else {' '            asked = before' '            return' '        }' '    }' '}' >"$DIR/Bad.swift"
run
expect 1 "restoring state in a guard's else over several lines fails"
expect_out "Bad.swift:5"
rm "$DIR/Bad.swift"

rm -rf "$DIR"
run
expect 2 "a tree with no file to check is an error, not a pass"

OUT=$(bash "$script" "$work" 2>&1); CODE=$?
expect 2 "a folder that is not a checkout is an error"

[ "$fail" = 0 ] && echo "search-cancelled-reads tests passed"
exit "$fail"
