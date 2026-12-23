import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

private let unshownSave =
    "Saved. Couldn't show it yet. The server had a problem. Pull down to refresh."

private final class Answers: @unchecked Sendable {
    private let lock = NSLock()
    private var answers: [UnreleasedList]

    init(_ answers: [UnreleasedList]) {
        self.answers = answers
    }

    func next() -> UnreleasedList {
        lock.withLock { answers.count > 1 ? answers.removeFirst() : answers[0] }
    }
}

private actor Replies {
    private var answers: [Result<SearchPage, RequestFailure>]

    init(_ answers: [Result<SearchPage, RequestFailure>]) {
        self.answers = answers
    }

    func next() -> Result<SearchPage, RequestFailure> {
        answers.count > 1 ? answers.removeFirst() : answers[0]
    }
}

@MainActor
@Suite("A saved row waits for the results to be read again", .timeLimit(.minutes(1)))
struct SavedRowReadTests {
    let rig = Rig()

    private func submitted(_ page: SearchPage) async throws -> (SearchModel, ResultsModel) {
        await rig.search.onSearch { _ in page }
        let model = rig.searchModel()
        await model.submit("daft")
        return (model, try #require(model.results))
    }

    @Test("a saved row stays saving until the results are read again")
    func rowWaitsForTheRead() async throws {
        let hit = Fixture.track("t1")
        let saved = Fixture.track("t1", owned: Fixture.owned(.pending))
        let (model, results) = try await submitted(Fixture.page([hit]))
        let gate = Gate()
        await rig.search.onSearch { _ in
            await gate.pass()
            return Fixture.page([saved])
        }

        let saving = Task { await model.rows.save(hit) }
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        let during = try #require(model.rows.row(for: hit, at: 0).save)
        await gate.open()
        await saving.finished()
        model.disappear()

        #expect(during.state == .saving)
        #expect(!during.isEnabled)
        #expect(results.plainResults == [saved])
    }

    @Test("a save whose results cannot be read again says so on its row")
    func failedReadShowsOnTheRow() async throws {
        let hit = Fixture.track("t1")
        let (model, _) = try await submitted(Fixture.page([hit]))
        await rig.search.onSearch { _ in .failure(.refused(.server)) }

        await model.rows.save(hit)
        model.disappear()

        #expect(
            model.rows.row(for: hit, at: 0).error
                == unshownSave)
    }

    @Test("an unreleased song whose list cannot be read again after its save says so on its row")
    func failedUnreleasedReadShowsOnTheRow() async throws {
        let leak = UnreleasedHit(identityKey: "leak", title: "Leak") {
            $0.artistName = "Daft Punk"
            $0.audioLinks = [Fixture.source("leak")]
        }
        await rig.search.onUnreleased { _ in [leak] }
        let (model, _) = try await submitted(Fixture.page([Fixture.track("t1")]))
        await rig.search.onUnreleased { _ in .failure(.timedOut) }
        let row = model.rows.unreleasedRow(leak)

        await model.rows.save(row.saveHit)
        model.disappear()

        #expect(
            model.rows.unreleasedRow(leak).error
                == "Saved. Couldn't show it yet. The server took too long to answer. "
                + "Pull down to refresh.")
    }

    @Test("a look while a download runs that fails keeps the save's read queued behind it")
    func failedPollKeepsTheQueuedRead() async throws {
        let pending = Fixture.track("t1", owned: Fixture.owned(.pending))
        let plain = Fixture.track("t2")
        let saved = Fixture.track("t2", owned: Fixture.owned(.pending))
        let (model, results) = try await submitted(Fixture.page([pending, plain]))
        let gate = Gate()
        let replies = Replies([.failure(.timedOut), .success(Fixture.page([pending, saved]))])
        await rig.search.onSearch { _ in
            await gate.pass()
            return await replies.next()
        }

        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 5)
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        let saving = Task { await model.rows.save(plain) }
        try await rig.library.log.waitForCalls(1)
        await gate.open()
        await saving.finished()
        model.disappear()

        #expect(results.plainResults == [pending, saved])
        #expect(model.rows.row(for: plain, at: 0).error == nil)
    }

    @Test("pulling to refresh while a queued read runs looks again once it ends")
    func refreshWaitsForTheQueuedRead() async throws {
        let pending = Fixture.track("t1", owned: Fixture.owned(.pending))
        let ready = Fixture.track("t1", owned: Fixture.owned(.ready))
        let (model, results) = try await submitted(Fixture.page([pending]))
        let gate = Gate()
        let replies = Replies([.success(Fixture.page([pending])), .success(Fixture.page([ready]))])
        await rig.search.onSearch { _ in
            await gate.pass()
            return await replies.next()
        }

        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 5)
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        let refreshing = Task { await model.refresh() }
        await gate.open()
        await refreshing.finished()
        model.disappear()

        #expect(results.plainResults == [ready])
    }

    @Test("a saved track whose results could not be read again is not offered for saving again")
    func savedButUnreadIsNotSavedTwice() async throws {
        let hit = Fixture.track("t1")
        let (model, _) = try await submitted(Fixture.page([hit]))
        await rig.search.onSearch { _ in .failure(.refused(.server)) }

        await model.rows.save(hit)
        await model.rows.save(hit)
        model.disappear()

        #expect(model.rows.row(for: hit, at: 0).save?.isEnabled == false)
        #expect(await rig.library.log.calls.count == 1)
    }

    @Test("a pull that reads the results again clears the message that asked for it")
    func pullClearsTheRefreshMessage() async throws {
        let hit = Fixture.track("t1")
        let saved = Fixture.track("t1", owned: Fixture.owned(.pending))
        let (model, results) = try await submitted(Fixture.page([hit]))
        await rig.search.onSearch { _ in .failure(.refused(.server)) }
        await model.rows.save(hit)
        await rig.search.onSearch { _ in Fixture.page([saved]) }

        await model.refresh()
        model.disappear()

        #expect(model.rows.row(for: hit, at: 0).error == nil)
        #expect(results.plainResults == [saved])
    }

    @Test("a pull on results that failed to load loads them")
    func pullReloadsFailedResults() async throws {
        let hit = Fixture.track("t1")
        await rig.search.onSearch { _ in .failure(.refused(.server)) }
        let model = rig.searchModel()
        await model.submit("daft")
        let results = try #require(model.results)
        await rig.search.onSearch { _ in Fixture.page([hit]) }

        await model.refresh()
        model.disappear()

        #expect(results.plainResults == [hit])
    }

    @Test("a saved track whose page could not be read again stays saved when another page is read")
    func otherPageReadKeepsTheGuard() async throws {
        let first = Fixture.track("t1")
        let second = Fixture.track("t2")
        let savedFirst = Fixture.track("t1", owned: Fixture.owned(.pending))
        let (model, results) = try await submitted(Fixture.page([first], hasMore: true))
        await rig.search.onSearch { request in
            request.offset == 0
                ? Fixture.page([first], hasMore: true) : Fixture.page([second], offset: 1)
        }
        await results.loadMore()
        await rig.search.onSearch { request in
            request.offset == 0
                ? .success(Fixture.page([savedFirst], hasMore: true))
                : .failure(.refused(.server))
        }

        await model.rows.save(second)
        await model.rows.save(first)
        await model.rows.save(second)
        model.disappear()
        results.select(.track)

        #expect(results.filteredHits == [savedFirst, second])
        #expect(model.rows.row(for: second, at: 0).save?.state == .saving)
        #expect(model.rows.row(for: second, at: 0).error == unshownSave)
        #expect(await rig.library.log.calls.count == 2)
    }

    @Test("a save while an artist's unreleased list is read waits for that read, then reads again")
    func saveWhileTheListIsRead() async throws {
        let plain = UnreleasedHit(identityKey: "leak", title: "Leak") {
            $0.artistName = "Artist r1"
            $0.audioLinks = [Fixture.source("leak")]
        }
        let owned = UnreleasedHit(identityKey: "leak", title: "Leak") {
            $0.artistName = "Artist r1"
            $0.audioLinks = [Fixture.source("leak")]
            $0.ownership = Fixture.owned(.pending)
        }
        let artist = Fixture.artist("r1")
        await rig.search.onSearch { _ in Fixture.page([artist]) }
        let model = rig.feature.makeUnreleasedList(try #require(DetailTarget(hit: artist)))
        await rig.detail.set(unreleased: .success(UnreleasedList(items: [plain])))
        await model.load()
        let answers = Answers([
            UnreleasedList(items: [plain]),
            UnreleasedList(items: [owned]),
        ])
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "", behind: gate)
        await rig.detail.onUnreleased { _ in .success(answers.next()) }

        let checking = Task { await model.checkAgain() }
        try await rig.detail.log.waitForCalls(2, matching: { $0.isArtistUnreleased })
        let saving = Task { await model.actions.save(model.actions.unreleasedRow(plain).saveHit) }
        try await rig.library.log.waitForCalls(1)
        await gate.open()
        await checking.finished()
        await saving.finished()
        model.stop()

        #expect(model.view.rows.map(\.id) == ["leak"])
        #expect(model.view.rows.map(\.card) == [.saving])
        #expect(model.view.rows.map(\.error) == [nil])
    }
}

extension FakeDetailServer.Call {
    fileprivate var isArtistUnreleased: Bool {
        if case .artistUnreleased = self { return true }
        return false
    }
}
