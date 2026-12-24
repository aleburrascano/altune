import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneStrings
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite("An artist's unreleased songs load, fail and are tried again", .timeLimit(.minutes(1)))
struct UnreleasedListModelTests: UnreleasedListSuite {
    let rig = Rig()
    let artist = Fixture.artist("r1")

    @Test("the full list is the server's list for the artist, with no filter")
    func loadsTheFullList() async throws {
        let model = try await makeModel()
        await rig.detail.set(
            unreleased: .success(found([Fixture.leak("a"), Fixture.leak("b", versions: 2)])))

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
        await rig.detail.set(unreleased: .success(found([Fixture.leak("a")])))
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
        await rig.detail.set(unreleased: .success(found([Fixture.leak("a")])))

        let retrying = Task { await model.retry() }
        try await rig.detail.log.waitForCalls(2, matching: { $0 == asked("") })
        try #require(model.view.isLoading)
        try #require(model.view.failure == nil)

        await gate.open()
        await retrying.finished()

        #expect(!model.view.isLoading)
        #expect(model.view.rows.map(\.id) == ["a"])
    }

    @Test("a retry while two reads run waits for both, so the newer one's answer shows first")
    func retryWaitsForEveryRead() async throws {
        let model = try await makeModel()
        await rig.detail.onUnreleased { query in
            .success(found([Fixture.leak(query.isEmpty ? "a" : "x")]))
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
}
