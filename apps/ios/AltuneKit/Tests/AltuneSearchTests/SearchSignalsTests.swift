import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@MainActor
private final class Seen {
    var typed = 0
    var shown: [(searchID: String, count: Int)] = []
    var created: [String] = []
    var failed: [AddFailure] = []
    var retried: [String] = []
    var rowsShown: [String] = []

    var signals: SearchSignals {
        SearchSignals(
            resultsShown: { [self] searchID, results in shown.append((searchID, results.count)) },
            trackCreated: { [self] key, trackID in created.append("\(key)>\(trackID)") },
            addFailed: { [self] _, failure in failed.append(failure) },
            retryRequested: { [self] trackID in retried.append(trackID) },
            typedSearch: { [self] in typed += 1 },
            rowShowsAdded: { [self] key in rowsShown.append(key) })
    }
}

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct SearchSignalsTests {
    private let rig = Rig()
    private let seen = Seen()

    private var feature: SearchFeature {
        SearchFeature(
            servers: SearchServers(
                search: rig.search, detail: rig.detail, favorites: rig.favorites,
                library: rig.library),
            playback: rig.playback, clock: rig.clock, signals: seen.signals)
    }

    @Test("[discover.query.submit] a typed search that commits is told to the port once")
    func typedCommit() async throws {
        let model = feature.makeSearchModel()
        await rig.search.onSearch { request in Fixture.page([], query: request.query) }

        model.edit("daft")
        try await rig.clock.waitForSleepers(2)
        #expect(seen.typed == 0)
        rig.clock.advance(by: SearchModel.searchDebounceSeconds)
        await model.settled()

        #expect(seen.typed == 1)
    }

    @Test("[discover.query.submit] a first page with results is shown to the port once")
    func firstPageShown() async {
        let model = feature.makeSearchModel()
        await rig.search.onSearch { request in
            Fixture.page([Fixture.track("t1"), Fixture.track("t2")], query: request.query)
        }

        await model.submit("daft")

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

        #expect(seen.created == ["\(RowActions.saveKey(hit))>saved-1"])
        #expect(seen.rowsShown == [RowActions.saveKey(hit)])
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
