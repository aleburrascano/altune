import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneStrings
import AltuneTestSupport
import Foundation
import Testing

private func leak(_ id: String, versions: Int = 0) -> UnreleasedHit {
    UnreleasedHit(
        identityKey: IdentityKey(id), title: "Leak \(id)",
        versions: (0..<versions).map { UnreleasedVersion(title: "v\($0)") })
}

private func found(_ items: [UnreleasedHit], pending: Bool = false) -> UnreleasedList {
    UnreleasedList(items: items, isPending: pending)
}

private func asked(_ query: String) -> FakeDetailServer.Call {
    .artistUnreleased(Fixture.source("r1"), "Artist r1", matching: query)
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

        #expect(model.rows.map(\.id) == ["a", "b"])
        #expect(model.rows.map(\.versionsText) == [nil, "2 versions"])
        #expect(await unreleasedCalls() == [asked("")])
        #expect(!model.isLoading)
        #expect(model.failure == nil)
    }

    @Test("an artist that could not be found is looked up again on retry, then its list loads")
    func retryLoadFindsTheArtist() async throws {
        await rig.search.onSearch { _ in .failure(.timedOut) }
        let model = rig.feature.makeUnreleasedList(try #require(DetailTarget(hit: artist)))
        await rig.detail.set(unreleased: .success(found([leak("a")])))
        await model.load()
        #expect(model.rows.isEmpty)

        await rig.search.onSearch { _ in Fixture.page([Fixture.artist("r1")]) }
        await model.retryLoad()

        #expect(model.rows.map(\.id) == ["a"])
    }

    @Test("a source that does not serve unreleased songs shows a failure, not an empty list")
    func unservedIsAFailure() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(.unserved))

        await model.load()

        #expect(model.failure == Strings.Search.Unreleased.Unavailable.failed)
        #expect(model.view.count == nil)
        #expect(model.view.emptyText == nil)
    }

    @Test("typing sends the text as q once the person pauses, and the old list stays meanwhile")
    func searchesAfterThePause() async throws {
        let model = try await makeModel()
        await rig.detail.onUnreleased { query in
            .success(found(query.isEmpty ? [leak("a"), leak("b")] : [leak("b")]))
        }
        await model.load()

        model.edit("  b ")
        #expect(model.rows.count == 2)
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: UnreleasedQuery.searchDebounceSeconds)
        await model.settled()

        #expect(model.query == "b")
        #expect(model.rows.map(\.id) == ["b"])
        #expect(await unreleasedCalls() == [asked(""), asked("b")])
        #expect(model.emptyText == "No matches for “b”.")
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
        rig.clock.advance(by: UnreleasedQuery.searchDebounceSeconds)
        await model.settled()

        #expect(await unreleasedCalls() == [asked(""), asked("lea")])
    }

    @Test("a query is no longer than the server takes")
    func capsTheQuery() {
        let long = String(repeating: "a", count: 300)

        #expect(UnreleasedQuery.normalized(long).count == UnreleasedQuery.maximumCodePoints)
        #expect(UnreleasedQuery.normalized("  x\n") == "x")
        #expect(UnreleasedQuery.emptyText(for: "") == "No playable songs for this artist.")
    }

    @Test("a query is cut at the server's 200 code points, not at 200 characters")
    func capsTheQueryInCodePoints() {
        let accented = String(repeating: "e\u{301}", count: 150)

        #expect(
            UnreleasedQuery.normalized(accented).unicodeScalars.count
                == UnreleasedQuery.maximumCodePoints)
    }

    @Test("a new text shows as loading while it is asked, and the old list stays meanwhile")
    func loadingForANewText() async throws {
        let model = try await makeModel()
        await rig.detail.onUnreleased { query in
            .success(found(query.isEmpty ? [leak("a"), leak("b")] : [leak("b")]))
        }
        await model.load()
        #expect(!model.isLoading)
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "b", behind: gate)

        model.edit("b")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: UnreleasedQuery.searchDebounceSeconds)
        try await rig.detail.log.waitForCalls(1, matching: { $0 == asked("b") })

        #expect(model.isLoading)
        #expect(model.rows.map(\.id) == ["a", "b"])
        await gate.open()
        await model.settled()
        #expect(!model.isLoading)
        #expect(model.rows.map(\.id) == ["b"])
    }

    @Test("a look again at a pending list of the same text does not show as loading")
    func pendingLookIsNotLoading() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([leak("a")], pending: true)))
        await model.load()
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "", behind: gate)

        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: UnreleasedQuery.pendingPollSeconds)
        try await rig.detail.log.waitForCalls(2, matching: { $0 == asked("") })

        #expect(!model.isLoading)
        #expect(model.rows.map(\.id) == ["a"])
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
        await model.retry()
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

        #expect(model.isLoading)
        #expect(model.failure == nil)
        await gate.open()
        await retrying.finished()
        #expect(!model.isLoading)
        #expect(model.rows.map(\.id) == ["a"])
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

        #expect(model.isLoading)
        await gate.open()
        await checking.finished()
        #expect(!model.isLoading)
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
        await rig.detail.holdUnreleased(matching: "x", behind: gate)

        model.edit("x")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: UnreleasedQuery.searchDebounceSeconds)
        try await rig.detail.log.waitForCalls(1, matching: { $0 == asked("x") })
        model.edit("")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: UnreleasedQuery.searchDebounceSeconds)
        await model.settled()
        await gate.open()
        for _ in 0..<200 { await Task.yield() }

        #expect(model.query == "")
        #expect(model.rows.map(\.id) == ["all"])
    }

    @Test("a list that is still pending is asked again every 10 seconds, until it is not pending")
    func pollsWhilePending() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([leak("a")], pending: true)))
        await model.load()
        #expect(model.isStillFinding)

        try await rig.clock.waitForSleepers(1)
        await rig.detail.set(unreleased: .success(found([leak("a"), leak("b")])))
        rig.clock.advance(by: UnreleasedQuery.pendingPollSeconds)
        try await eventually { model.rows.count == 2 }

        #expect(!model.isStillFinding)
        #expect(!model.isBudgetSpent)
        #expect(await unreleasedCalls() == [asked(""), asked("")])
        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("after 3 minutes of pending the person can check again, which starts the 3 minutes over")
    func pollBudget() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([], pending: true)))
        await model.load()

        for round in 1...UnreleasedQuery.maximumPendingPolls {
            try await rig.clock.waitForSleepers(1)
            rig.clock.advance(by: UnreleasedQuery.pendingPollSeconds)
            try await rig.detail.log.waitForCalls(round + 1, matching: { $0 == asked("") })
        }
        try await eventually { model.isBudgetSpent }

        #expect(!model.isStillFinding)
        #expect(rig.clock.pendingDeadlines.isEmpty)
        #expect(await unreleasedCalls().count == UnreleasedQuery.maximumPendingPolls + 1)
        #expect(UnreleasedQuery.maximumPendingPolls == 18)

        await model.checkAgain()

        #expect(!model.isBudgetSpent)
        #expect(model.isStillFinding)
        model.stop()
    }

    @Test("a list that cannot be loaded says why and loads again on request")
    func failsThenRetries() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .failure(.timedOut))
        await model.load()
        let text = "Couldn't load unreleased songs. The server took too long to answer. Try again."
        #expect(model.failure == text)
        #expect(model.list == nil)

        await rig.detail.set(unreleased: .success(found([leak("a")])))
        await model.retry()

        #expect(model.failure == nil)
        #expect(model.rows.map(\.id) == ["a"])
    }

    @Test("a page that cannot find its artist asks for nothing")
    func unresolvable() async throws {
        await rig.search.onSearch { _ in Fixture.page([]) }
        let model = rig.feature.makeUnreleasedList(try #require(DetailTarget(hit: artist)))

        await model.load()

        #expect(model.resolution.phase == .missing)
        #expect(await unreleasedCalls().isEmpty)
    }
}
