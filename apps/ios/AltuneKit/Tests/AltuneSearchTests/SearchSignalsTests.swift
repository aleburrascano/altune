import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

final class IssuedIDs: @unchecked Sendable {
    private let lock = NSLock()
    private var count = 0

    func next() -> SearchID {
        lock.withLock {
            count += 1
            return "id-\(count)"
        }
    }
}

@MainActor
final class Seen {
    var typed = 0
    var shown: [(searchID: String, count: Int)] = []
    var created: [String] = []
    var failed: [AddFailure] = []
    var retried: [String] = []
    var rowsShown: [String] = []
    var suggestRequests = 0
    var suggestionsShown = 0
    var picked: [Int] = []
    var left: [String] = []
    var pages: [String?] = []
    var pagesFinished = 0
    var history: [String] = []
    var busy: [String] = []
    var listed: [(searchID: String, count: Int)] = []
    var added: [String] = []
    var reports: [SearchWork] = []
    var reportedAbout: [String?] = []

    var signals: SearchSignals {
        SearchSignals(
            resultsShown: { [self] searchID, results in
                shown.append((searchID.value, results.count))
            },
            trackCreated: { [self] key, trackID in created.append("\(key.value)>\(trackID.value)")
            },
            addFailed: { [self] _, failure in failed.append(failure) },
            retryRequested: { [self] trackID in retried.append(trackID.value) },
            typedSearch: { [self] in typed += 1 },
            rowShowsAdded: { [self] key in rowsShown.append(key.value) },
            suggestRequested: { [self] in suggestRequests += 1 },
            suggestionsShown: { [self] in suggestionsShown += 1 },
            suggestionPicked: { [self] position in picked.append(position) },
            searchLeft: { [self] searchID in left.append(searchID.value) },
            pageRequested: { [self] searchID in
                pages.append(searchID?.value)
                return { [self] in pagesFinished += 1 }
            },
            historyRead: { [self] reappeared, afterClear in
                history.append("\(reappeared)/\(afterClear)")
            },
            rowShowsBusy: { [self] key in busy.append(key.value) },
            resultsListed: { [self] searchID, results in
                listed.append((searchID.value, results.count))
            },
            resultAdded: { [self] hit, searchID in added.append("\(hit.title)@\(searchID.value)") },
            failed: { [self] work, about, _ in
                reports.append(work)
                reportedAbout.append(about)
            })
    }
}

@MainActor
@Suite("Search tells the telemetry port what a person did", .timeLimit(.minutes(1)))
struct SearchSignalsTests {
    private let rig = Rig()
    private let seen = Seen()

    private var feature: SearchFeature {
        SearchFeature(
            servers: SearchServers(
                search: rig.search, detail: rig.detail, favorites: rig.favorites,
                library: rig.library),
            playback: rig.playback, clock: rig.clock, signals: seen.signals,
            makeEventID: { Rig.eventID })
    }

    @Test("[discover.query.submit] a typed search that commits is told to the port once")
    func typedCommit() async throws {
        let model = feature.makeSearchModel()
        await rig.search.onSearch { request in Fixture.page([], query: request.query) }

        model.edit("daft")
        try await rig.clock.waitForSleepers(2)
        #expect(seen.typed == 0)
        rig.clock.advance(by: SearchQuery.searchDebounceSeconds)
        await model.settled()

        #expect(seen.typed == 1)
    }

    @Test("[discover.query.submit] a submitted search is told to the port, a too short one is not")
    func submitSignals() async {
        let model = feature.makeSearchModel()
        await rig.search.onSearch { request in Fixture.page([], query: request.query) }

        await model.submit("d")
        #expect(seen.typed == 0)
        await model.submit("daft")

        #expect(seen.typed == 1)
    }

    @Test("[discover.query.submit] a first page with results is shown once a row appears")
    func firstPageShown() async {
        let model = feature.makeSearchModel()
        await rig.search.onSearch { request in
            Fixture.page([Fixture.track("t1"), Fixture.track("t2")], query: request.query)
        }

        await model.submit("daft")

        #expect(seen.shown.isEmpty)
        model.results?.rowAppeared()
        model.results?.rowAppeared()
        #expect(seen.shown.count == 1)
        #expect(seen.shown.first?.searchID == "search-1")
        #expect(seen.shown.first?.count == 2)
    }

    @Test("an empty first page is not shown to the port")
    func emptyPageNotShown() async {
        let model = feature.makeSearchModel()
        await rig.search.onSearch { request in Fixture.page([], query: request.query) }

        await model.submit("daft")

        #expect(seen.shown.isEmpty)
    }

    @Test("[discover.result.add] a successful add tells the port the track exists, then the row")
    func addSucceeds() async {
        let rows = feature.makeSearchModel().rows
        let hit = Fixture.track("t1")

        await rows.save(hit)

        #expect(seen.created == ["\(hit.saveKey.value)>saved-1"])
        #expect(seen.rowsShown == [hit.saveKey.value])
        #expect(seen.failed.isEmpty)
        #expect(seen.retried.isEmpty)
    }

    @Test("[discover.result.add] a failed add tells the port why and starts nothing else")
    func addFails() async {
        let rows = feature.makeSearchModel().rows
        await rig.library.fail(with: .offline)

        await rows.save(Fixture.track("t1"))

        #expect(seen.failed == [.network])
        #expect(seen.created.isEmpty)
        #expect(seen.rowsShown.isEmpty)
    }

    @Test(
        "each way an add can fail is told as network, rejected or server",
        arguments: [
            (RequestFailure.timedOut, AddFailure.network),
            (.refused(.rejected), .rejected),
            (.refused(.conflict), .rejected),
            (.refused(.server), .server),
            (.unreadableReply, .server),
        ])
    func failureKinds(failure: RequestFailure, expected: AddFailure) {
        #expect(AddFailure(failure) == expected)
    }

    @Test("[discover.suggestion.pick] suggestions are told as requested, shown and picked")
    func suggestions() async throws {
        let model = feature.makeSearchModel()
        await rig.search.onSuggest { _ in [Suggestion(text: "daft punk", kind: .artist)] }
        await rig.search.onSearch { request in Fixture.page([], query: request.query) }

        model.edit("daf")
        try await rig.clock.waitForSleepers(2)
        rig.clock.advance(by: SearchModel.suggestionDebounceSeconds)
        await model.suggestionsSettled()
        model.suggestionPicked(at: 0)

        #expect(seen.suggestRequests == 1)
        #expect(seen.suggestionsShown == 1)
        #expect(seen.picked == [0])
    }

    @Test("no suggestions found means none are told as shown")
    func noSuggestionsFound() async throws {
        let model = feature.makeSearchModel()
        await rig.search.onSuggest { _ in [] }
        await rig.search.onSearch { request in Fixture.page([], query: request.query) }

        model.edit("daf")
        try await rig.clock.waitForSleepers(2)
        rig.clock.advance(by: SearchModel.suggestionDebounceSeconds)
        await model.suggestionsSettled()

        #expect(seen.suggestRequests == 1)
        #expect(seen.suggestionsShown == 0)
    }

    @Test("[discover.query.submit] leaving the results, or searching again, is told once each")
    func searchLeft() async {
        let model = feature.makeSearchModel()
        await rig.search.onSearch { request in
            Fixture.page([Fixture.track("t1")], query: request.query)
        }
        await model.submit("daft")
        await model.submit("punk")
        model.disappear()

        #expect(seen.left.count == 2)
        #expect(seen.left.allSatisfy { $0.hasPrefix("search-") })
    }

    @Test("[discover.more.load] loading the next page tells the port when it starts and ends")
    func nextPage() async {
        let first = Fixture.page([Fixture.track("t1")], hasMore: true, searchID: "s-1")
        let second = Fixture.page([Fixture.track("t2")], offset: 1, hasMore: false, searchID: "s-1")
        await rig.search.onSearch { $0.offset == 0 ? first : second }
        let model = feature.makeSearchModel()
        await model.submit("daft")
        await model.results?.loadMore()

        #expect(seen.pages == ["s-1"])
        #expect(seen.pagesFinished == 1)
    }

    @Test("[discover.result.add] only an add that starts saving tells the port the row is busy")
    func busyOnlyForAnAdd() async {
        let rows = feature.makeSearchModel().rows
        let fresh = Fixture.track("t1")

        await rows.save(Fixture.track("t2", owned: Fixture.owned(.ready)))
        await rows.save(Fixture.track("t3", owned: Fixture.owned(.failed, id: "u3")))
        #expect(seen.busy.isEmpty)

        await rows.save(fresh)
        #expect(seen.busy == [fresh.saveKey.value])
    }

    @Test("[discover.recent.clear] clearing the history tells the port what is read back")
    func historyReadAfterClear() async {
        let model = feature.makeSearchModel()
        await rig.search.onHistory { [HistoryEntry(query: "daft punk")] }
        await model.appear()
        await rig.search.onHistory { [] }

        await model.recent.clear()

        #expect(seen.history == ["0/true"])
    }

    @Test("[discover.recent.clear] a clear the server refused tells the port no read after a clear")
    func noHistoryReadAfterRefusedClear() async {
        let model = feature.makeSearchModel()
        await rig.search.onHistory { [HistoryEntry(query: "daft punk")] }
        await model.appear()
        await rig.search.onClear { .failure(.timedOut) }

        await model.recent.clear()

        #expect(model.recent.clearFailure != nil)
        #expect(model.recent.entries == .loaded([HistoryEntry(query: "daft punk")]))
        #expect(!seen.history.contains { $0.hasSuffix("/true") })
    }

    @Test("[acquisition.track.retry] a retry of a failed track is told as a retry, not as an add")
    func retryIsNotAnAdd() async {
        let rows = feature.makeSearchModel().rows
        let hit = Fixture.track("t1", owned: Fixture.owned(.failed, id: "u9"))

        await rows.save(hit)

        #expect(seen.retried == ["u9"])
        #expect(seen.created.isEmpty)
        #expect(seen.rowsShown.isEmpty)
        #expect(rows.isRetry(hit))
    }
}
