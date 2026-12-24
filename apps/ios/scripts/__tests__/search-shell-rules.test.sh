#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
script=$PWD/search-shell-rules.sh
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
    var text = ""
    func load() async {
        guard list != nil else { return }
        if let found, found.isFresh { show(found) }
        if case .success(let list) = answer { show(list) }
        guard case let .loaded(current) = pages else { return }
        guard
            let searchID = ShownReport.due(
                on: firstPage, hits: hits, reported: shownFor)
        else { return }
        if value == nil, let found = lookUp() { show(found) }
        poll.start(
            while: { [weak self] in self?.isAcquiring == true },
            refresh: { await self.load() })
        let pages = loaded ?? []
        let state = tracks?.state ?? .loading
        let count = items?.count ?? 0
        looks += 1
        waiting -= 1
        let keys = list.entries.map(\.key)
        let failure = owned.flatMap(\.self)
        self.filter = filter
        if let found { show(found) }
        for hit in hits { mark(hit) }
        guard await clock.pause(seconds: 1) else { return }
        guard let self else { return }
        guard !isClearing else { return }
        if let found { show(found) }
        guard step.readsFirst else { return }
        await fetch()
        if isOpen { close() }
        await fetch()
        guard SaveAll.starts(isSaving: isSaving, batch: batch) else { return }
        await fetch()
        guard step.goesOn else { return }
        await reads.run { await read() }
    }
}
extension Task where Failure == Never {}
extension Loader where Value == HitList {}
func refreshPages(where wanted: (SearchPage) -> Bool) async {
    await readPages(where: wanted)
}
func start(
    while isAcquiring: @escaping () -> Bool,
    refresh: @escaping () async -> Void
) {}
SWIFT
run
expect 0 "wiring, nil checks, empty strings and type constraints pass"
expect_out "no rule"

plant() { printf '%s\n' "final class Bad { func f() { $1 } }" >"$DIR/Bad.swift"; run; expect 1 "$2"; expect_out "Bad.swift:1"; rm "$DIR/Bad.swift"; }
plant 'switch state { default: break }' "a switch fails"
plant 'let a = isOn ? 1 : 2' "a ternary fails"
plant 'if a { x() } else if b { y() }' "an else if fails"
plant 'guard a && b else { return }' "&& fails"
plant 'guard a || b else { return }' "|| fails"
plant 'guard state == .idle else { return }' "a comparison with a value fails"
plant 'guard looks < limit else { return }' "an ordering comparison fails"
plant 'let words = "Saved"' "a string literal fails"

block() { printf '%s\n' "final class Bad {" "    func f() {" "$1" "    }" "}" >"$DIR/Bad.swift"; run; expect 1 "$2"; expect_out "Bad.swift:3"; expect_out "$3"; rm "$DIR/Bad.swift"; }
block '        if added, !wrote { return }' "two checks joined by a comma fail" "comma-joined condition"
block '        guard task == nil, isAcquiring() else { return }' "a comma-joined guard fails" "comma-joined condition"
block '        while !Task.isCancelled, isAcquiring(), allows(looks) {' "a comma-joined while fails" "comma-joined condition"
block "$(printf '%s\n' '        guard' '            !isSaving,' '            !batch.isEmpty' '        else { return }')" "a comma-joined guard over lines fails" "comma-joined condition"
block '        if case .refused(.notFound) = error { state = .loaded(value) }' "a case pattern matching a nested value fails" "case pattern that decides"
block '        guard case .loaded = pages else { return }' "a case pattern that binds nothing fails" "case pattern that decides"
block '        } else if case .failed = state { retry() }' "an else if case fails" "else if"
block '        failure = FailureMessage.text(error, words) ?? failure' "?? that falls back to state fails" "?? that falls back"
block '            ?? hit.favoriteKey.flatMap { key in errors.message(for: .favorite(key)) }' "?? with an expression fails" "?? that falls back"
block "$(printf '%s\n' '        guard !batch.isEmpty else { return }' '        guard !isSaving else { return }')" "a rule split into a collection guard fails" "collection test in a condition"
block '        if found.count > 0 { announce() }' "a count in a condition fails" "comparison"
block '        for hit in hits where !hit.isRetry { mark(hit) }' "a where clause fails" "where clause"
block '        } catch where error.isCancelled {' "a catch where fails" "where clause"
block '        hits.filter { hit in !hit.isRetry }' "a filter closure fails" "a selection over a collection"
block '        let next = hits.first(where: { hit in hit.isOwned })' "a first-where search fails" "a selection over a collection"
block '        let order = added.sorted()' "a sort fails" "a selection over a collection"
block '        onAdded?(added.map { index in unsaved[index] })' "a closure passed to map fails" "a closure over a collection"
block '        if let text = FailureMessage.text(error, words) { failure = text }' "precedence by if let fails" "precedence by if let"
block "$(printf '%s\n' '        guard !isSaving else { return }' '        guard !isBusy else { return }')" "two guards on stored Bools fail" "a start decision split across guards"
block "$(printf '%s\n' '        guard hit != nil else { return }' '' '        guard list != nil else {' '            return' '        }')" "a guard after a guard fails across a blank line" "a start decision split across guards"
block "$(printf '%s\n' '        guard hit.saveState.isActionable else { return }' '        if isSaving(hit) { return }')" "a guard then an early if fails" "a start decision split across guards"
block "$(printf '%s\n' '        if isSaving(hit) { return }' '        guard hit.saveState.isActionable else { return }')" "an early if then a guard fails" "a start decision split across guards"
block "$(printf '%s\n' '        if isClearing { return }' '        guard let before = entries.value else { return }')" "an early if then a binding guard fails" "a start decision split across guards"
block "$(printf '%s\n' '        guard hit.saveState.isActionable else { return false }' '        return !isSaving(hit)')" "a guard that returns a Bool fails" "a Bool decided by an early return"
block '        if isBusy { return true }' "an if that returns a Bool fails" "a Bool decided by an early return"
block "$(printf '%s\n' '        guard !isSaving' '        else {' '            return' '        }' '        guard !isBusy else { return }')" "a guard whose else spans lines, then a guard, fails" "a start decision split across guards"
block "$(printf '%s\n' '        guard' '            hit.saveState.isActionable' '        else { return }' '        if isSaving(hit) { return }')" "a guard whose condition spans lines, then an early if, fails" "a start decision split across guards"
block "$(printf '%s\n' '        guard hit.saveState.isActionable' '        else {' '            return false' '        }')" "a guard that returns a Bool over several lines fails" "a Bool decided by an early return"
block '        keys?.first != nil' "a first nil test fails" "a collection test"
block '        if hits.last == nil { return }' "a last nil test fails" "a collection test"
block '        let unsaved = Array(tracks.drop { track in track.ownership != nil })' "a drop closure fails" "a selection over a collection"
block '        let head = tracks.prefix { track in track.isOwned }' "a prefix closure fails" "a selection over a collection"
block '        pending.removeAll { key in done.contains(key) }' "a removeAll closure fails" "a selection over a collection"
block '        let rowUnread = awaitingRead.contains(key)' "a contains test fails" "a selection over a collection"
block '    package static let kinds: [HitKind] = [.artist, .track]' "a list of cases written out fails" "a rule as a list of cases"
block '        if !sent.wrote { return }' "an early exit written as an if fails" "an early exit written as an if"
block '        if !cleared { entries = .loaded(before) }' "state restored by a negated if fails" "state set by an if"
block '        if isStale { failure = nil }' "state set by a one-line if fails" "state set by an if"
block '        let rowUnread = Array(awaitingRead).firstIndex(of: key) != nil' "a firstIndex search fails" "a selection over a collection"
block '        lastIndex = hits.indices.max()' "a max with no closure fails" "a selection over a collection"
block '        if failure != nil { removeFailures.set(.favoriteList, nil) }' "a mutating call in a one-line if on a nil test fails" "state set by an if"
block "$(printf '%s\n' '        if !cleared {' '            entries = .loaded(before)' '        }')" "state restored in a multi-line negated if fails" "state set by an if"
block "$(printf '%s\n' '        if !cleared {' '            pending.insert(key)' '        }')" "a mutating call in a multi-line negated if fails" "state set by an if"
block "        _ = hits.first { \$0.isSaved }" "a first with a trailing closure fails" "a selection over a collection"
block '        let index = hits.firstIndex { hit in hit.isSaved }' "a firstIndex with a trailing closure fails" "a selection over a collection"
block "        let lowest = counts.min { \$0.rank }" "a min with a trailing closure fails" "a selection over a collection"
block "$(printf '%s\n' '        if cleared == false {' '            entries = clearing.shownOnFailure' '        }')" "state restored in a multi-line if on == false fails" "state set by an if"
block "$(printf '%s\n' '        if failure != nil {' '            entries = clearing.shownOnFailure' '        }')" "state restored in a multi-line if on != nil fails" "state set by an if"
block "        _ = hits.contains { \$0.isSaved }" "a contains with a trailing closure fails" "a closure handed to contains"
block "$(printf '%s\n' '        let any = hits.contains {' "            \$0.isSaved" '        }')" "a contains with a multi-line trailing closure fails" "a closure handed to contains"
block "$(printf '%s\n' '        _ = hits.max {' "            Hit.isEarlier(\$0, \$1)" '        }')" "a max whose closure body is on the next lines fails" "a closure handed to max"
block '        _ = hits.max { (a, b) in a.title.isEarlier(b.title) }' "a max with a bracketed closure fails" "a closure handed to max"
block "$(printf '%s\n' '        let saved = hits.first {' "            \$0.isSaved" '        }')" "a first with a multi-line trailing closure fails" "a closure handed to first"
block '        let picked = hits.pick(by: order) { hit in hit.isSaved }' "a trailing closure on any other member call fails" "a closure handed to pick"
block "        let saved = hits.count(where: { \$0.isSaved })" "count(where:) with a closure by label fails" "a grouping or count rule"
block '        let saved = hits.count(where: isSaved)' "count(where:) with a named predicate fails" "a grouping or count rule"
block "        let grouped = Dictionary(grouping: hits, by: { \$0.kind })" "Dictionary(grouping:by:) fails" "a grouping or count rule"
block "        _ = parted.partition(by: { \$0.isSaved })" "partition(by:) with a closure by label fails" "a closure handed to partition"
block "        let rest = hits.trimmingPrefix(while: { \$0.isSaved })" "trimmingPrefix(while:) with a closure by label fails" "a closure handed to trimmingPrefix"
block "        let keys = hits.map({ \$0.isSaved })" "map with a closure in brackets fails" "a closure handed to map"
block "        let picked = hits.pick(by: order, where: { \$0.isSaved })" "a closure by label to any other member call fails" "a closure handed to pick"
block "$(printf '%s\n' '        let any = hits.pick(where: {' "            \$0.isSaved" '        })')" "a closure by label over several lines fails" "a closure handed to pick"
block "$(printf '%s\n' "        if hits.pick(where: { \$0.isSaved }) {" '            show()' '        }')" "a closure by label inside an if condition fails" "a closure handed to pick"
printf '%s\n' 'final class Bad {' '    func f() {' '        let saved = hits' "            .first { \$0.isSaved }" '    }' '}' >"$DIR/Bad.swift"
run
expect 1 "a selection on a continuation line fails"
expect_out "Bad.swift:4"
rm "$DIR/Bad.swift"
block "        let saved = hits.lazy.compactMap { \$0.favoriteKey }.first" "a compactMap with a trailing closure fails" "a closure over a collection"
block "$(printf '%s\n' '        let shownKinds: [HitKind] = [' '            .artist,' '            .track,' '        ]')" "a list of cases over several lines fails" "a rule as a list of cases"
block "$(printf '%s\n' '        let grouped = Dictionary(' "            grouping: hits, by: { \$0.kind })")" "Dictionary(grouping:by:) wrapped onto the next line fails" "a grouping or count rule"
block "$(printf '%s\n' '        let saved = hits.count(' "            where: { \$0.isSaved })")" "count(where:) wrapped onto the next line fails" "a grouping or count rule"
block "$(printf '%s\n' '        _ = parted.partition(' "            by: { \$0.isSaved })")" "partition(by:) wrapped onto the next line fails" "a closure handed to partition"
block '        _ = parted.partition(by: \.isSaved)' "partition(by:) with a key path fails" "a closure handed to partition"
block '        _ = parted.partition(by: \SearchHit.isSaved)' "partition(by:) with a key path that names its type fails" "a closure handed to partition"
inrefresh() {
  printf '%s\n' 'final class Bad {' '    func f() {' '        poll.start(' '            while: { [weak self] in self?.isAcquiring == true },' '            refresh: { [weak self] in' '                guard let self else { return }' "${@:3}" '                await refresh()' '            }' '        )' '    }' '}' >"$DIR/Bad.swift"
  run; expect 1 "$1"; expect_out "Bad.swift:7"; expect_out "$2"; rm "$DIR/Bad.swift"
}
inrefresh "a one-line negated if that sets state inside a multi-line closure argument fails" "state set by an if" '                if !isAcquiring { tracks = nil }'
inrefresh "a multi-line negated if that sets state inside a multi-line closure argument fails" "state set by an if" '                if !isAcquiring {' '                    tracks = nil' '                }'
inrefresh "an if that only returns inside a multi-line closure argument fails" "an early exit written as an if" '                if isAcquiring { return }'
inrefresh "a case pattern that binds nothing inside a multi-line closure argument fails" "case pattern that decides" '                if case .loaded = resolution {' '                    await refresh()' '                }'
inrefresh "a one-line if that sets state inside a multi-line closure argument fails" "state set by an if" '                if isAcquiring { lastPoll = polls }'
inrefresh "two condition guards in a row inside a multi-line closure argument fail" "a start decision split across guards" '                guard isAcquiring else { return }' '                guard isVisible else { return }'
inrefresh "a test joined to guard let self inside a multi-line closure argument fails" "comma-joined condition" '                guard let self, isAcquiring else { return }'
printf '%s\n' 'final class Bad {' '    func f() {' '        poll.start(while: {' '            [weak self] in self?.isAcquiring == true' '        }) { [weak self] in' '            await self?.refresh()' '        }' '    }' '' '    func later() {' '        if !isAcquiring { tracks = nil }' '    }' '}' >"$DIR/Bad.swift"
run
expect 1 "an if after a trailing closure that follows a multi-line closure argument fails"
expect_out "Bad.swift:11"
expect_out "state set by an if"
rm "$DIR/Bad.swift"
block '        guard let self, isAcquiring else { return }' "a test joined to guard let self fails" "comma-joined condition"
block '        guard let self = self, !isVisible else { return }' "a test joined to guard let self = self fails" "comma-joined condition"
block "$(printf '%s\n' '        if let added = sent.added {' '            lastAdded = added' '        }')" "a property set inside a multi-line if let fails" "precedence by if let"
block "$(printf '%s\n' '        if let added {' '            self.lastAdded = added' '        }')" "a property set inside a multi-line shorthand if let fails" "precedence by if let"
block '        let rest = hits.trimmingPrefix(while: \.isSaved)' "trimmingPrefix(while:) with a key path fails" "a closure handed to trimmingPrefix"

cat >"$DIR/Wiring.swift" <<'SWIFT'
final class Wiring {
    func saved() {
        if sent.wrote { awaitingRead.insert(key) }
        while let next = line.first {
            line.removeFirst()
        }
        if tracks == nil {
            let loader = Loader.tracks(of: source)
            tracks = loader
        }
        let ended = await reads.run { asked in await readOnce(asked) }
        await marks.read { answer in show(answer) }
        let sent = await writes.write(key) { writing in await send(writing) }
        let added = await rows.saveAll(unsaved) { [library] writing in await add(writing) }
        group.addTask { await Self.saveOne(track) }
        related = frame.loader(.refreshRelated) { server, source in
            try await server.relatedTracks(of: source)
        }
        let keys = hits.map(\.saveKey)
        let shown = pages.flatMap(\.shownHits)
        let added = await saves.writeAll(hits.map(\.saveKey), send)
        if let failure {
            entries = clearing.shownOnFailure
        }
        guard let self else { return }
        guard let first = hits.first, let key = first.favoriteKey else { return }
        poll.start(
            while: { [weak self] in self?.isAcquiring == true },
            refresh: { [weak self] in await self?.refresh() }
        )
    }
}
SWIFT
run
expect 0 "a Bool fact gating a mark, and a lazy build on a nil test, pass"
rm "$DIR/Wiring.swift"
block '        let added = min(added.count, batch.count)' "min fails" "arithmetic"
block '        return !hits.isEmpty' "an isEmpty test outside a condition fails" "a collection test"
block '        keys = shown.union(busy)' "a set union fails" "set algebra"
block '        keys = shown.subtracting(removed)' "a set subtraction fails" "set algebra"
block '        let failed = asked - added' "arithmetic fails" "arithmetic"
block '        show(.loaded(loadedPages + [page]))' "joining arrays with + fails" "arithmetic"
block '        read += page.shownHits' "a compound add of a value fails" "arithmetic"

rm -rf "$DIR"
run
expect 2 "a tree with no file to check is an error, not a pass"

OUT=$(bash "$script" "$work" 2>&1); CODE=$?
expect 2 "a folder that is not a checkout is an error"

[ "$fail" = 0 ] && echo "search-shell-rules tests passed"
exit "$fail"
