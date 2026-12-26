#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
script=$PWD/search-ordered-reads.sh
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
    private let reads = ReadQueue()
    let list = Loader(signals: signals, about: nil) {
        try await detail.albumPage(of: source)
    }
    let content = Loader(
        signals: signals, about: nil
    ) { () async throws(RequestFailure) -> Content in
        try await detail.artistPage(of: source)
    }
    let related = frame.loader(.refreshRelated) { server, source in
        try await server.artistPage(of: source)
    }

    static func searching(_ target: DetailTarget, in search: any SearchServer) -> Find {
        { () async throws(RequestFailure) -> FoundPage? in try await search.page(of: target) }
    }

    static func readingAlbum(of target: DetailTarget, from detail: any DetailServer) -> Find {
        { () async throws(RequestFailure) -> FoundPage? in
            try await detail.albumPage(of: target)
        }
    }

    func load() async {
        await reads.run { await lookUp() }
    }

    private func lookUp() async {
        let page = try? await search.search(request)
        await again()
    }

    private func again() async {
        _ = try? await search.history()
    }

    func fetch() async {
        let ticket = tickets.issue(for: query)
        await answer(ticket)
    }

    private func answer(_ ticket: ReadTicket) async {
        _ = try? await detail.artistUnreleased(of: source, artistName: name, matching: query)
    }

    func favourites() async {
        await reads.run {
            let all = try? await favorites.list()
            use(all)
        }
    }

    func favourites(fileID: String = #fileID, line: Int = #line, column: Int = #column) async {
        await reads.run(fileID: fileID, line: line, column: column) { asked in
            _ = try? await favorites.list()
        }
    }

    func saved(_ key: SaveKey) async {
        await reads.run(about: key) { asked in _ = try? await search.search(request) }
    }

    func typed(_ query: String) {
        task = Task { [weak self] in await self?.suggest(query) }
    }
}
SWIFT
cat >"$DIR/Marks.swift" <<'SWIFT'
final class Marks {
    private let reads: ReadQueue

    nonisolated init() {
        reads = ReadQueue()
    }

    func read() async {
        await reads.run { _ = try? await self.favorites.list() }
    }
}
SWIFT
run
expect 0 "reads in a Loader, a ReadQueue turn, a ticketed function or their private callees pass"
expect_out "runs in its turn"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    func load() async {
        _ = try? await search.history()
    }
}
SWIFT
run
expect 1 "a read outside any turn fails"
expect_out "Bad.swift:3"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    func load() async {
        await reads.run { await lookUp() }
    }

    func refresh() async {
        await lookUp()
    }

    private func lookUp() async {
        _ = try? await search.search(request)
    }
}
SWIFT
run
expect 1 "a read whose function is also called outside its turn fails"
expect_out "Bad.swift:11"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    private var tickets = NewestReadTickets()

    func suggest(_ query: String) async {
        let ticket = tickets.issue(for: query)
        _ = try? await search.page(of: query)
        tickets.end()
    }

    func again(_ query: String) async {
        guard !tickets.isReading else { return }
        _ = try? await search.page(of: query)
    }
}
SWIFT
run
expect 1 "a read beside the newest-read tickets, in a function that issues none, fails"
expect_out "Bad.swift:12"
grep -q "Bad.swift:6" <<<"$OUT" && failed "a read in the function that issues its ticket should pass: $OUT"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    func load() async {
        let port = search
        entries = (try? await port.history()) ?? []
    }
}
SWIFT
run
expect 1 "a read through a local name for the server fails"
expect_out "Bad.swift:4"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    let related = pages.loader(.refreshRelated) { server, source in
        try await server.albumPage(of: source)
    }
}
SWIFT
run
expect 1 "a read handed to a loader builder other than the detail frame's fails"
expect_out "Bad.swift:3"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    func open() async {
        _ = try? await detail.albumPage(of: target)
        _ = try? await server.artistPage(of: target)
        _ = try? await search.page(of: target)
    }
}
SWIFT
run
expect 1 "an album page, artist page or found page read outside any turn fails"
expect_out "Bad.swift:3"
expect_out "Bad.swift:4"
expect_out "Bad.swift:5"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    static func searching(_ target: DetailTarget, in search: any SearchServer) -> Loose {
        { () async throws(RequestFailure) -> FoundPage? in try await search.page(of: target) }
    }
}
SWIFT
run
expect 1 "a read in a closure a function returns as anything but a page's Find fails"
expect_out "Bad.swift:3"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    private let reads = ReadQueue()
    private let pageReads = ReadQueue()

    func refresh() async {
        await reads.run { await lookAgain() }
    }

    func loadMore() async {
        await pageReads.run { await next() }
    }
}
SWIFT
run
expect 1 "two read queues in one file fail"
expect_out "one of 2 read queues"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    private let reads = ReadQueue()

    func refresh() async {
        await pageReads.run { await lookAgain() }
    }
}
SWIFT
run
expect 1 "a read on a queue the file does not declare fails"
expect_out "a read queue this file does not own"
rm "$DIR/Bad.swift"

cat >"$DIR/Writes.swift" <<'SWIFT'
final class Writes {
    func save(_ track: NewTrack) async {
        await saves.write(key) { writing in
            _ = try? await library.addTrack(track, writing)
        }
    }

    private func send(_ query: String, _ writing: Writing) async {
        try? await search.record(query: query, writing)
    }
}
SWIFT
run
expect 0 "a write token passed as a parameter passes"
expect_out "runs in its turn"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    private var kept: Any?
    private var later: (@Sendable () async -> Void)?

    func report(_ report: WrongAlbumReport) async {
        _ = await writes.write(key) { writing in Task { _ = await self.send(report, writing) }; return nil }
    }

    private func send(_ query: String, _ writing: Writing) async {
        Task<Void, Never> { try? await search.record(query: query, writing) }
        kept = writing
        later = { [search] in try? await search.clearHistory(writing) }
        held.append(writing)
    }
}
SWIFT
run
expect 1 "a write token taken into a Task, kept, captured by a kept closure or appended fails"
expect_out "Bad.swift:6: a write token taken into a Task"
expect_out "Bad.swift:10: a server write fired in a Task"
expect_out "Bad.swift:11: a write token kept"
expect_out "Bad.swift:12: a write token captured by a kept closure"
expect_out "Bad.swift:13: a write token kept"
rm "$DIR/Bad.swift"

cat >"$DIR/Owner.swift" <<'SWIFT'
final class Owner {
    private let marks: WriteMarks<FavoriteKey>

    init(readCounter: ReadCounter) {
        marks = WriteMarks(readCounter: readCounter)
    }
}
SWIFT
cat >"$DIR/Kept.swift" <<'SWIFT'
final class Kept {
    @ObservationIgnored private let writes = WriteMarks<SaveKey>()
}
SWIFT
cat >"$DIR/SearchFeature.swift" <<'SWIFT'
struct SearchFeature {
    init() {
        let readCounter = ReadCounter()
    }
}
SWIFT
run
expect 0 "one stored WriteMarks per type, built where it is declared or in an init, and the feature's one clock pass"
rm "$DIR/Owner.swift" "$DIR/Kept.swift" "$DIR/SearchFeature.swift"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    @ObservationIgnored private let writes = WriteMarks<SaveKey>()
    @ObservationIgnored private let spare: WriteMarks<SaveKey>

    func add() async {
        await WriteMarks<FavoriteKey>().write(key) { writing in await send(writing) }
        let fresh = WriteMarks<FavoriteKey>(readCounter: readCounter)
        spare = WriteMarks(readCounter: ReadCounter())
        let asked = ReadCounter.next()
        var order = WriteOrder<Int>()
        let stamp = readCounter.next()
        let token = readCounter.begin([key], in: &order)
        let shared = AltuneSearch.ReadCounter()
        let sharedStamp = AltuneSearch.ReadCounter.next()
    }
}
SWIFT
run
expect 1 "a second stored WriteMarks, one built in place or in a local, a second clock, or a stamp or token made outside the queue, fails"
expect_out "Bad.swift:13: a second read counter"
expect_out "Bad.swift:14: a read stamp or write token made outside the read queue"
expect_out "Bad.swift:3: a second WriteMarks in one type"
expect_out "Bad.swift:6: a WriteMarks built in place"
expect_out "Bad.swift:7: a WriteMarks built in place"
expect_out "Bad.swift:8: a second read counter"
expect_out "Bad.swift:9: a read stamp or write token made outside the read queue"
expect_out "Bad.swift:10: a read stamp or write token made outside the read queue"
expect_out "Bad.swift:11: a read stamp or write token made outside the read queue"
expect_out "Bad.swift:12: a read stamp or write token made outside the read queue"
grep -q "Bad.swift:2:" <<<"$OUT" && failed "the first stored WriteMarks should pass: $OUT"
rm "$DIR/Bad.swift"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    func fetch() async -> RequestFailure? {
        let asked = readCounter.ask()
        readCounter.settle(asked)
        readCounter.land([key], in: &order)
        return await readCounter.read { asked in await answer(asked) }
    }
}
SWIFT
run
expect 1 "a read stamp asked, settled or landed outside the queue fails"
expect_out "Bad.swift:3: a read stamp or write token made outside the read queue"
expect_out "Bad.swift:4: a read stamp or write token made outside the read queue"
expect_out "Bad.swift:5: a read stamp or write token made outside the read queue"
grep -q "Bad.swift:6:" <<<"$OUT" && failed "a read through the counter's own read should pass: $OUT"
rm "$DIR/Bad.swift"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    func fetch() async -> RequestFailure? {
        let asked = access.setup.counter.ask()
        let stamp = counter.next()
        sharedCounter.settle(asked)
        self.counter.land([key], in: &order)
        let token = setup.Counter.begin([key], in: &order)
        return await access.setup.counter.read { asked in await answer(asked) }
    }
}
SWIFT
run
expect 1 "a read stamp asked through a counter held under another name fails"
expect_out "Bad.swift:3: a read stamp or write token made outside the read queue"
expect_out "Bad.swift:4: a read stamp or write token made outside the read queue"
expect_out "Bad.swift:5: a read stamp or write token made outside the read queue"
expect_out "Bad.swift:6: a read stamp or write token made outside the read queue"
expect_out "Bad.swift:7: a read stamp or write token made outside the read queue"
grep -q "Bad.swift:8:" <<<"$OUT" && failed "a read through the counter's own read should pass: $OUT"
rm "$DIR/Bad.swift"

cat >"$DIR/SearchFeature.swift" <<'SWIFT'
struct SearchFeature {
    init() {
        let readCounter = ReadCounter()
        let rows = RowActions(readCounter: ReadCounter())
        var counter = ReadCounter()
    }
}
SWIFT
run
expect 1 "a second clock built in the feature fails"
expect_out "SearchFeature.swift:4: a second read counter"
expect_out "SearchFeature.swift:5: a second read counter"
grep -q "SearchFeature.swift:3:" <<<"$OUT" && failed "the feature's first clock should pass: $OUT"
rm "$DIR/SearchFeature.swift"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    @ObservationIgnored private let writes = WriteMarks<SaveKey>()

    func add() async {
        let results = ResultsModel(poll: poll, readCounter: .init(), signals: signals)
        let other: ReadCounter = .init()
        let fresh: WriteMarks<SaveKey> = .init(readCounter: readCounter)
        let built = WriteMarks<SaveKey>.init(readCounter: readCounter)
    }
}
SWIFT
run
expect 1 "a clock or WriteMarks built by .init fails"
expect_out "Bad.swift:5: a read counter built by .init"
expect_out "Bad.swift:6: a read counter built by .init"
expect_out "Bad.swift:7: a WriteMarks built in place"
expect_out "Bad.swift:8: a WriteMarks built in place"
rm "$DIR/Bad.swift"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    private var kept: Optional<Writing> = nil
    private var token: Writing?
    private var kept: [Writing] = []
}
SWIFT
run
expect 1 "a write token kept in a property fails"
expect_out "Bad.swift:2: a write token kept in a let or var"
expect_out "Bad.swift:3: a write token kept in a let or var"
expect_out "Bad.swift:4: a write token kept in a let or var"
rm "$DIR/Bad.swift"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    func add() async {
        Task { _ = try? await favorites.add(ref) }
    }
}
SWIFT
run
expect 1 "a favourite add fired in a Task fails"
expect_out "Bad.swift:3: a server write fired in a Task"
rm "$DIR/Bad.swift"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    func clear(_ writing: Writing) async {
        Task(priority: .high) { [search] in try? await search.record(query: query, writing) }
        Task { try? await search.clearHistory(writing) }
        Task { try? await detail.reportWrongAlbum(report, writing) }
    }
}
SWIFT
run
expect 1 "a history or wrong-album write fired in a Task fails"
expect_out "Bad.swift:3: a server write fired in a Task"
expect_out "Bad.swift:4: a server write fired in a Task"
expect_out "Bad.swift:5: a server write fired in a Task"
rm "$DIR/Bad.swift"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    func save() async {
        Task.detached {
            _ = try? await library.addTrack(track)
        }
        let saved = try? await library.addTrack(track)
    }
}
SWIFT
run
expect 1 "a save sent from a detached Task over several lines fails"
expect_out "Bad.swift:4: a server write fired in a Task"
grep -q "Bad.swift:6" <<<"$OUT" && failed "a save outside the Task should pass: $OUT"
rm "$DIR/Bad.swift"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    private var tickets = NewestReadTickets()

    func fetch() async {
        let answer = try? await detail.artistUnreleased(of: source, artistName: name, matching: query)
        let issued = tickets.issue(asking: query)
        show(answer, issued)
    }
}
SWIFT
run
expect 1 "a ticket stamped after its read fails"
expect_out "Bad.swift:6: a read stamped after its answer"
rm "$DIR/Bad.swift"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    private var tickets = NewestReadTickets()

    func fetch() async {
        let issued = tickets.issue(asking: query)
        await answer(issued.ticket)
    }

    private func answer(_ ticket: ReadTicket) async {
        let answer = await read(ticket.query)
        if isNewest { show(answer, asked: tickets.issue(asking: ticket.query).asked) }
    }

    private func read(_ query: String) async -> Answer {
        await pull(query)
    }

    private func pull(_ query: String) async -> Answer {
        try? await detail.artistUnreleased(of: source, artistName: name, matching: query)
    }
}
SWIFT
run
expect 1 "a ticket stamped after a read made in a function it called first fails"
expect_out "Bad.swift:11: a read stamped after its answer"
grep -q "Bad.swift:5:" <<<"$OUT" && failed "a ticket stamped before the read should pass: $OUT"
rm "$DIR/Bad.swift"

cat >"$DIR/Bad.swift" <<'SWIFT'
final class Bad {
    private var suggestionTickets = NewestReadTickets()

    private func suggest(_ query: Query) async {
        let found = (try? await search.page(of: query)) ?? []
        let ticket = suggestionTickets.issue(for: query.text)
        show(found, ticket)
    }

    private func fetch() async -> RequestFailure? {
        let ticket = tickets.issue(for: query)
        return await readCounter.read { asked in await answer(hit, ticket: ticket, asked: asked) }
    }
}
SWIFT
run
expect 1 "a ticket issued for its query after its read fails"
expect_out "Bad.swift:6: a read stamped after its answer"
grep -q "Bad.swift:11:" <<<"$OUT" && failed "a ticket issued for its query before the read should pass: $OUT"
rm "$DIR/Bad.swift"

CORE="$app/AltuneKit/Sources/AltuneSearch/Core"
mkdir -p "$CORE"
cat >"$CORE/Token.swift" <<'SWIFT'
struct Held {
    let writing: Writing
}
SWIFT
run
expect 1 "a write token kept in Core fails"
expect_out "Token.swift:2: a write token kept in a let or var"
rm -rf "$CORE"

rm -rf "$DIR"
run
expect 2 "a tree with no file to check is an error, not a pass"

OUT=$(bash "$script" "$work" 2>&1); CODE=$?
expect 2 "a folder that is not a checkout is an error"

[ "$fail" = 0 ] && echo "search-ordered-reads tests passed"
exit "$fail"
