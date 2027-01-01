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
    var left: [String] = []
    var history: [String] = []
    var busy: [String] = []
    var listed: [(searchID: String, count: Int)] = []
    var added: [String] = []
    var reports: [SearchWork] = []
    var reportedAbout: [String?] = []

    var signals: SearchSignals {
        SearchSignals {
            $0.resultsShown = { [self] searchID, results in
                shown.append((searchID.value, results.count))
            }
            $0.trackCreated = { [self] key, trackID in
                created.append("\(key.value)>\(trackID.value)")
            }
            $0.addFailed = { [self] _, failure in failed.append(failure) }
            $0.retryRequested = { [self] trackID in retried.append(trackID.value) }
            $0.typedSearch = { [self] in typed += 1 }
            $0.rowShowsAdded = { [self] key in rowsShown.append(key.value) }
            $0.searchLeft = { [self] searchID in left.append(searchID.value) }
            $0.historyRead = { [self] reappeared, afterClear in
                history.append("\(reappeared)/\(afterClear)")
            }
            $0.rowShowsBusy = { [self] key in busy.append(key.value) }
            $0.resultsListed = { [self] searchID, results in
                listed.append((searchID.value, results.count))
            }
            $0.resultAdded = { [self] hit, searchID in
                added.append("\(hit.title)@\(searchID.value)")
            }
            $0.failed = { [self] work, about, _ in
                reports.append(work)
                reportedAbout.append(about?.text)
            }
        }
    }
}

@MainActor
@Suite("Search tells the telemetry port what a person did", .timeLimit(.minutes(1)))
struct SearchSignalsTests {
    private let rig = Rig()
    private let seen = Seen()

    @Test("[discover.query.submit] a typed search that commits is told to the port once")
    func typedCommit() async throws {
        let model = rig.feature(signals: seen.signals).makeSearchModel()
        await rig.search.onSearch { request in Fixture.page([], query: request.query.text) }

        model.edit("daft")
        try await rig.clock.waitForSleepers(1)
        try #require(seen.typed == 0)
        rig.clock.advance(by: 0.3)
        await model.settled()

        #expect(seen.typed == 1)
    }

    @Test("[discover.query.submit] a submitted search is told to the port, a too short one is not")
    func submitSignals() async throws {
        let model = rig.feature(signals: seen.signals).makeSearchModel()
        await rig.search.onSearch { request in Fixture.page([], query: request.query.text) }

        await model.submit("d")
        try #require(seen.typed == 0)

        await model.submit("daft")

        #expect(seen.typed == 1)
    }

    @Test("[discover.query.submit] a first page with results is shown once a row appears")
    func firstPageShown() async throws {
        let model = rig.feature(signals: seen.signals).makeSearchModel()
        await rig.search.onSearch { request in
            Fixture.page([Fixture.track("t1"), Fixture.track("t2")], query: request.query.text)
        }

        await model.submit("daft")
        try #require(seen.shown.isEmpty)

        model.results?.rowAppeared()
        model.results?.rowAppeared()

        #expect(seen.listed.map(\.count) == [2])
        #expect(seen.shown.count == 1)
        #expect(seen.shown.first?.searchID == "search-1")
        #expect(seen.shown.first?.count == 2)
    }

    @Test("[discover.result.add] a successful add tells the port the track exists, then the row")
    func addSucceeds() async {
        let rows = rig.feature(signals: seen.signals).makeSearchModel().rows
        let hit = Fixture.track("t1")

        await rows.save(hit)

        #expect(seen.created == ["identity-t1>saved-1"])
        #expect(seen.rowsShown == ["identity-t1"])
        #expect(seen.failed.isEmpty)
        #expect(seen.retried.isEmpty)
    }

    @Test("[discover.result.add] a failed add tells the port why and starts nothing else")
    func addFails() async {
        let rows = rig.feature(signals: seen.signals).makeSearchModel().rows
        await rig.library.fail(with: .offline)

        await rows.save(Fixture.track("t1"))

        #expect(seen.failed == [.network])
        #expect(seen.created.isEmpty)
        #expect(seen.rowsShown.isEmpty)
    }

    @Test("[discover.query.submit] leaving the results, or searching again, is told once each")
    func searchLeft() async {
        let model = rig.feature(signals: seen.signals).makeSearchModel()
        await rig.search.onSearch { request in
            Fixture.page([Fixture.track("t1")], query: request.query.text)
        }
        await model.submit("daft")
        await model.submit("punk")
        model.disappear()

        #expect(seen.left == ["search-1", "search-1"])
    }

    @Test("[discover.result.add] only an add that starts saving tells the port the row is busy")
    func busyOnlyForAnAdd() async throws {
        let rows = rig.feature(signals: seen.signals).makeSearchModel().rows
        let fresh = Fixture.track("t1")

        await rows.save(Fixture.track("t2", owned: Fixture.owned(.ready)))
        await rows.save(Fixture.track("t3", owned: Fixture.owned(.failed, id: "u3")))
        try #require(seen.busy.isEmpty)

        await rows.save(fresh)

        #expect(seen.busy == ["identity-t1"])
    }

    @Test("[discover.recent.clear] clearing the history tells the port what is read back")
    func historyReadAfterClear() async {
        let model = rig.feature(signals: seen.signals).makeSearchModel()
        await rig.search.onHistory { [HistoryEntry(query: "daft punk")] }
        await model.appear()
        await rig.search.onHistory { [] }

        await model.recent.clear()

        #expect(seen.history == ["0/true"])
    }

    @Test("[discover.recent.clear] a clear the server refused tells the port no read after a clear")
    func noHistoryReadAfterRefusedClear() async {
        let model = rig.feature(signals: seen.signals).makeSearchModel()
        await rig.search.onHistory { [HistoryEntry(query: "daft punk")] }
        await model.appear()
        await rig.search.onClear { .failure(.timedOut) }

        await model.recent.clear()

        #expect(model.recent.clearFailure != nil)
        #expect(!seen.history.contains { $0.hasSuffix("/true") })
    }

    @Test("[acquisition.track.retry] a retry of a failed track is told as a retry, not as an add")
    func retryIsNotAnAdd() async {
        let rows = rig.feature(signals: seen.signals).makeSearchModel().rows
        let hit = Fixture.track("t1", owned: Fixture.owned(.failed, id: "u9"))

        await rows.save(hit)

        #expect(seen.retried == ["u9"])
        #expect(seen.created.isEmpty)
        #expect(seen.rowsShown.isEmpty)
    }
}
