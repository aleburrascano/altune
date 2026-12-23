import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneStrings
import AltuneTestSupport
import Foundation
import Testing

private func leak(_ id: String, versions: Int = 0) -> UnreleasedHit {
    UnreleasedHit(identityKey: IdentityKey(id), title: "Leak \(id)") {
        $0.versions = (0..<versions).map { UnreleasedVersion(title: "v\($0)") }
    }
}

private func found(_ items: [UnreleasedHit], pending: Bool = false) -> UnreleasedList {
    UnreleasedList(items: items, outcome: pending ? .pending : .answered)
}

private func asked(_ query: String) -> FakeDetailServer.Call {
    .artistUnreleased(Fixture.source("r1"), "Artist r1", matching: query)
}

private final class NumberedAnswers: @unchecked Sendable {
    private let lock = NSLock()
    private var asked = 0

    func next() -> Result<UnreleasedList, RequestFailure> {
        let number = lock.withLock {
            asked += 1
            return asked
        }
        return .success(found([leak("\(number)")], pending: true))
    }
}

@MainActor
@Suite(
    "An artist's unreleased songs are searched and followed while pending", .timeLimit(.minutes(1)))
struct UnreleasedListModelTests {
    let rig = Rig()
    let artist = Fixture.artist("r1")

    private func makeModel() async throws -> UnreleasedListModel {
        await rig.search.onSearch { _ in Fixture.page([Fixture.artist("r1")]) }
        return rig.feature.makeUnreleasedList(try #require(DetailTarget(hit: artist)))
    }

    private func cancelledReads() async -> [String] {
        await rig.detail.log.calls.compactMap {
            if case .unreleasedCancelled(let query) = $0 { return query }
            return nil
        }
    }

    private func unreleasedCalls() async -> [FakeDetailServer.Call] {
        await rig.detail.log.calls.filter {
            if case .artistUnreleased = $0 { return true }
            return false
        }
    }

    @Test("the full list is the server's list for the artist, with no filter")
    func loadsTheFullList() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([leak("a"), leak("b", versions: 2)])))

        await model.load()

        #expect(model.view.rows.map(\.id) == ["a", "b"])
        #expect(await unreleasedCalls() == [asked("")])
        #expect(!model.view.isLoading)
        #expect(model.view.failure == nil)
    }

    @Test("an artist that could not be found is looked up again on retry, then its list loads")
    func retryLoadFindsTheArtist() async throws {
        await rig.search.onSearch { _ in .failure(.timedOut) }
        let model = rig.feature.makeUnreleasedList(try #require(DetailTarget(hit: artist)))
        await rig.detail.set(unreleased: .success(found([leak("a")])))
        await model.load()
        try #require(model.view.rows.isEmpty)
        await rig.search.onSearch { _ in Fixture.page([Fixture.artist("r1")]) }

        await model.retryLoad()

        #expect(model.view.rows.map(\.id) == ["a"])
    }

    @Test("a source that does not serve unreleased songs shows a failure, not an empty list")
    func unservedIsAFailure() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(.unserved))

        await model.load()

        #expect(model.view.failure == Strings.Search.Unreleased.Unavailable.failed)
        #expect(model.view.count == nil)
        #expect(model.view.emptyText == nil)
    }

    @Test("typing sends the text as q once the person pauses, and the old list stays meanwhile")
    func searchesAfterThePause() async throws {
        let model = try await makeModel()
        await rig.detail.onUnreleased { query in
            .success(found(query.isEmpty ? [leak("a"), leak("b")] : []))
        }
        await model.load()

        model.edit("  b ")
        #expect(model.view.rows.count == 2)
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        await model.settled()

        #expect(model.view.rows.isEmpty)
        #expect(await unreleasedCalls() == [asked(""), asked("b")])
        #expect(model.view.emptyText == "No matches for “b”.")
    }

    @Test("typed text is sent as q after exactly 250 ms of quiet, not at 249 ms")
    func pauseIsTwoHundredFiftyMilliseconds() async throws {
        let model = try await makeModel()
        await model.load()
        model.edit("lea")
        try await rig.clock.waitForSleepers(1)

        rig.clock.advance(by: 0.249)
        let waitingAt249 = rig.clock.pendingDeadlines.count
        rig.clock.advance(by: 0.001)
        let waitingAt250 = rig.clock.pendingDeadlines.count
        rig.clock.advance(by: 1)
        await model.settled()

        #expect(waitingAt249 == 1)
        #expect(waitingAt250 == 0)
        #expect(await unreleasedCalls() == [asked(""), asked("lea")])
    }

    @Test("typing again before the pause ends sends only the last text")
    func debounces() async throws {
        let model = try await makeModel()
        await model.load()

        model.edit("l")
        try await rig.clock.waitForSleepers(1)
        model.edit("le")
        model.edit("lea")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        await model.settled()

        #expect(await unreleasedCalls() == [asked(""), asked("lea")])
    }

    @Test("a new text shows as loading while it is asked, and the old list stays meanwhile")
    func loadingForANewText() async throws {
        let model = try await makeModel()
        await rig.detail.onUnreleased { query in
            .success(found(query.isEmpty ? [leak("a"), leak("b")] : [leak("b")]))
        }
        await model.load()
        try #require(!model.view.isLoading)
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "b", behind: gate)
        model.edit("b")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        try await rig.detail.log.waitForCalls(1, matching: { $0 == asked("b") })
        try #require(model.view.isLoading)
        try #require(model.view.rows.map(\.id) == ["a", "b"])

        await gate.open()
        await model.settled()

        #expect(!model.view.isLoading)
        #expect(model.view.rows.map(\.id) == ["b"])
    }

    @Test("a look again at a pending list of the same text does not show as loading")
    func pendingLookIsNotLoading() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([leak("a")], pending: true)))
        await model.load()
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "", behind: gate)

        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 10)
        try await rig.detail.log.waitForCalls(2, matching: { $0 == asked("") })

        #expect(!model.view.isLoading)
        #expect(model.view.rows.map(\.id) == ["a"])
        await gate.open()
        model.stop()
    }

    @Test("a second retry while the first is asked sends nothing")
    func retryOnce() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .failure(.offline))
        await model.load()
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "", behind: gate)

        let first = Task { await model.retry() }
        try await rig.detail.log.waitForCalls(2, matching: { $0 == asked("") })
        await ended { await model.retry() }
        await gate.open()
        await first.finished()

        #expect(await unreleasedCalls().count == 2)
    }

    @Test("a retry after a failure shows as loading, with the error put away, while it is asked")
    func retryShowsWorking() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .failure(.offline))
        await model.load()
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "", behind: gate)
        await rig.detail.set(unreleased: .success(found([leak("a")])))

        let retrying = Task { await model.retry() }
        try await rig.detail.log.waitForCalls(2, matching: { $0 == asked("") })
        try #require(model.view.isLoading)
        try #require(model.view.failure == nil)

        await gate.open()
        await retrying.finished()

        #expect(!model.view.isLoading)
        #expect(model.view.rows.map(\.id) == ["a"])
    }

    @Test("check again shows as loading while it is asked")
    func checkAgainShowsWorking() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([leak("a")], pending: true)))
        await model.load()
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "", behind: gate)

        let checking = Task { await model.checkAgain() }
        try await rig.detail.log.waitForCalls(2, matching: { $0 == asked("") })
        try #require(model.view.isLoading)

        await gate.open()
        await checking.finished()

        #expect(!model.view.isLoading)
        model.stop()
    }

    @Test("an answer for a text that was replaced is not shown")
    func ignoresStaleAnswers() async throws {
        let model = try await makeModel()
        let gate = Gate()
        await rig.detail.onUnreleased { query in
            .success(found([leak(query.isEmpty ? "all" : "match")]))
        }
        await model.load()
        await rig.detail.holdUnreleased(matching: "x", behind: gate, evenIfCancelled: true)

        model.edit("x")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        try await rig.detail.log.waitForCalls(1, matching: { $0 == asked("x") })
        model.edit("")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        await model.settled()
        await gate.open()
        await ended { await model.readsEnded() }

        #expect(await unreleasedCalls() == [asked(""), asked("x"), asked("")])
        #expect(model.view.rows.map(\.id) == ["all"])
    }

    @Test("a list that is still pending is asked again every 10 seconds, until it is not pending")
    func pollsWhilePending() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([leak("a")], pending: true)))
        await model.load()
        try #require(model.view.isStillFinding)
        try await rig.clock.waitForSleepers(1)
        await rig.detail.set(unreleased: .success(found([leak("a"), leak("b")])))

        rig.clock.advance(by: 10)
        try await eventually { model.view.rows.count == 2 }

        #expect(!model.view.isStillFinding)
        #expect(!model.view.isBudgetSpent)
        #expect(await unreleasedCalls() == [asked(""), asked("")])
        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("a pending list is asked again after exactly 10 seconds, not at 9.999")
    func pendingPollIsTenSeconds() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([leak("a")], pending: true)))
        await model.load()
        try await rig.clock.waitForSleepers(1)

        rig.clock.advance(by: 9.999)
        let waitingAt9999 = rig.clock.pendingDeadlines.count
        let askedAt9999 = await unreleasedCalls()
        rig.clock.advance(by: 0.001)
        let waitingAt10 = rig.clock.pendingDeadlines.count
        try await rig.detail.log.waitForCalls(2, matching: { $0 == asked("") })
        model.stop()

        #expect(waitingAt9999 == 1)
        #expect(askedAt9999 == [asked("")])
        #expect(waitingAt10 == 0)
        #expect(await unreleasedCalls() == [asked(""), asked("")])
    }

    @Test("after 3 minutes of pending the person can check again, which starts the 3 minutes over")
    func pollBudget() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([], pending: true)))
        await model.load()

        for round in 1...18 {
            try await rig.clock.waitForSleepers(1)
            rig.clock.advance(by: 10)
            try await rig.detail.log.waitForCalls(round + 1, matching: { $0 == asked("") })
        }
        try await eventually { model.view.isBudgetSpent }
        try #require(!model.view.isStillFinding)
        try #require(rig.clock.pendingDeadlines.isEmpty)
        try #require(await unreleasedCalls().count == 19)

        await model.checkAgain()

        #expect(!model.view.isBudgetSpent)
        #expect(model.view.isStillFinding)
        model.stop()
    }

    @Test("a load while a pending list waits to be asked again keeps the wait it had")
    func loadKeepsThePendingWait() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([leak("a")], pending: true)))
        await model.load()
        try await rig.clock.waitForSleepers(1)

        rig.clock.advance(by: 5)
        await ended { await model.load() }
        rig.clock.advance(by: 5)

        try await rig.detail.log.waitForCalls(2, matching: { $0 == asked("") })
        model.stop()
    }

    @Test("leaving the list puts away the wait to look again and the wait for typed text")
    func stopEndsTheWaits() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([leak("a")], pending: true)))
        await model.load()
        try await rig.clock.waitForSleepers(1)
        model.edit("lea")
        try await rig.clock.waitForSleepers(2)

        model.stop()

        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("leaving the list while a typed text is asked cancels that read")
    func stopCancelsTheRead() async throws {
        let model = try await makeModel()
        await model.load()
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "x", behind: gate)
        model.edit("x")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        try await rig.detail.log.waitForCalls(1, matching: { $0 == asked("x") })

        model.stop()
        await gate.open()
        await ended { await model.refresh() }

        #expect(await cancelledReads() == ["x"])
        model.stop()
    }

    @Test("a new text cancels the read of the text it replaced")
    func newTextCancelsTheOldRead() async throws {
        let model = try await makeModel()
        await model.load()
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "x", behind: gate)
        model.edit("x")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        try await rig.detail.log.waitForCalls(1, matching: { $0 == asked("x") })

        model.edit("y")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        try await rig.detail.log.waitForCalls(1, matching: { $0 == asked("y") })
        await gate.open()
        await ended { await model.refresh() }

        #expect(await cancelledReads() == ["x"])
        model.stop()
    }

    @Test("a new text puts away the wait to look again at the pending list it replaced")
    func newTextEndsThePendingWait() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([leak("a")], pending: true)))
        await model.load()
        try await rig.clock.waitForSleepers(1)
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "x", behind: gate)

        model.edit("x")
        try await rig.clock.waitForSleepers(2)
        rig.clock.advance(by: 0.25)
        try await rig.detail.log.waitForCalls(1, matching: { $0 == asked("x") })

        #expect(rig.clock.pendingDeadlines.isEmpty)
        await gate.open()
        model.stop()
    }

    @Test("a new text's pending list gets its own 3 minutes, after the old text's ran out")
    func newTextStartsTheBudgetOver() async throws {
        let model = try await makeModel()
        await rig.detail.onUnreleased { query in
            .success(found([leak(query.isEmpty ? "a" : "x")], pending: true))
        }
        await model.load()
        for round in 1...18 {
            try await rig.clock.waitForSleepers(1)
            rig.clock.advance(by: 10)
            try await rig.detail.log.waitForCalls(round + 1, matching: { $0 == asked("") })
        }
        try await eventually { model.view.isBudgetSpent }

        model.edit("x")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        try await eventually { model.view.rows.map(\.id) == ["x"] }

        #expect(model.view.isStillFinding)
        #expect(!model.view.isBudgetSpent)
        model.stop()
    }

    @Test("a refresh while a pending list waits to look again does not use up one of its 18 looks")
    func refreshKeepsTheLooks() async throws {
        let model = try await makeModel()
        let answers = NumberedAnswers()
        await rig.detail.onUnreleasedAsked { _ in answers.next() }
        await model.load()
        try await rig.clock.waitForSleepers(1)
        await model.refresh()

        for look in 1...17 {
            try await rig.clock.waitForSleepers(1)
            rig.clock.advance(by: 10)
            let shown = IdentityKey("\(look + 2)")
            try await eventually { model.view.rows.map(\.id) == [shown] }
        }

        #expect(model.view.isStillFinding)
        #expect(!model.view.isBudgetSpent)
        model.stop()
    }

    @Test("a retry while two reads run waits for both, so the newer one's answer shows first")
    func retryWaitsForEveryRead() async throws {
        let model = try await makeModel()
        await rig.detail.onUnreleased { query in
            .success(found([leak(query.isEmpty ? "a" : "x")]))
        }
        await model.load()
        let older = Gate()
        await rig.detail.holdUnreleased(matching: "", behind: older)
        let refreshing = Task { await model.refresh() }
        try await rig.detail.log.waitForCalls(2, matching: { $0 == asked("") })
        let newer = Gate()
        await rig.detail.holdUnreleased(matching: "x", behind: newer)
        model.edit("x")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        try await rig.detail.log.waitForCalls(1, matching: { $0 == asked("x") })
        let retried = Gate()
        await rig.detail.holdUnreleased(matching: "x", behind: retried)

        let retrying = started { await model.retry() }
        await older.open()
        await ended(refreshing)
        await newer.open()
        try await rig.detail.log.waitForCalls(2, matching: { $0 == asked("x") })

        #expect(model.view.rows.map(\.id) == ["x"])
        await retried.open()
        await ended(retrying)
        model.stop()
    }

    @Test("a list that cannot be loaded says why")
    func fails() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .failure(.timedOut))

        await model.load()

        let text = "Couldn't load unreleased songs. The server took too long to answer. Try again."
        #expect(model.view.failure == text)
        #expect(model.view.rows.isEmpty)
        #expect(model.view.count == nil)
    }

    @Test("a page that cannot find its artist asks for nothing")
    func unresolvable() async throws {
        await rig.search.onSearch { _ in Fixture.page([]) }
        let model = rig.feature.makeUnreleasedList(try #require(DetailTarget(hit: artist)))

        await model.load()

        #expect(model.resolution.phase == .missing)
        #expect(await unreleasedCalls().isEmpty)
    }

    @Test("a pending unreleased list left and returned to is followed again")
    func unreleasedPollsOnReturn() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([leak("a")], pending: true)))
        await model.load()
        try await rig.clock.waitForSleepers(1)

        model.stop()
        await model.load()
        try await rig.clock.waitForSleepers(1)
        await rig.detail.set(unreleased: .success(found([leak("a"), leak("b")])))
        rig.clock.advance(by: 10)
        try await eventually { model.view.rows.count == 2 }
        model.stop()

        #expect(!model.view.isStillFinding)
    }
}
