import AltuneSearch
import AltuneSearchTesting
import AltuneTestSupport
import Testing

@MainActor
@Suite("Results pages are written by one read at a time", .timeLimit(.minutes(1)))
struct PageOrderTests {
    let rig = Rig()

    @Test("a next page asked before a pull that shortened the list is not added after it")
    func nextPageWaitsForThePull() async throws {
        let first = Fixture.page([Fixture.track("t1")]) {
            $0.hasMore = true
            $0.searchID = "s-1"
        }
        await rig.search.onSearch { _ in first }
        let model = rig.searchModel()
        await model.submit("daft")
        let results = try #require(model.results)
        let gate = Gate()
        let last = Fixture.page([Fixture.track("t1")]) {
            $0.hasMore = false
            $0.searchID = "s-1"
        }
        let second = Fixture.page([Fixture.track("t2")]) {
            $0.offset = 1
            $0.searchID = "s-1"
        }
        await rig.search.onSearch { request in
            guard request.offset == 0 else {
                await gate.pass()
                return second
            }
            return last
        }

        let paging = Task { await results.loadMore() }
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        let pulling = started { await model.refresh() }
        await gate.open()
        await ended(paging)
        await ended(pulling)
        model.disappear()
        results.select(.track)

        #expect(results.filteredHits.map(\.title) == ["Song t1"])
    }

    @Test("a load more cancelled while it waits for its turn leaves load more as it was")
    func cancelledLoadMoreLeavesItIdle() async throws {
        let first = Fixture.page([Fixture.track("t1")]) {
            $0.hasMore = true
            $0.searchID = "s-1"
        }
        await rig.search.onSearch { _ in first }
        let model = rig.searchModel()
        await ended { await model.submit("daft") }
        let results = try #require(model.results)
        let gate = Gate()
        await rig.search.onSearch { request in
            guard request.offset == 0 else {
                return Fixture.page([Fixture.track("t2")]) { $0.offset = 1 }
            }
            await gate.pass()
            return first
        }

        let pulling = Task { await model.refresh() }
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        let paging = Task { await results.loadMore() }
        try await eventually { results.morePages == .loading }
        paging.cancel()
        await ended(paging)

        #expect(results.morePages == .idle)
        await gate.open()
        await ended(pulling)
        model.disappear()
    }

    @Test("a saved row whose read failed stops saving once a later next page shows it")
    func nextPageReadsTheSavedRow() async throws {
        let first = Fixture.track("t1")
        let second = Fixture.track("t2")
        let savedSecond = Fixture.track("t2", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([first]) { $0.hasMore = true } }
        let model = rig.searchModel()
        await ended { await model.submit("daft") }
        let results = try #require(model.results)
        await rig.search.onSearch { _ in .failure(.refused(.server)) }
        await ended { await model.rows.save(second) }
        let savingBefore = model.rows.isSaving(second)
        await rig.search.onSearch { request in
            request.offset == 0
                ? Fixture.page([first]) { $0.hasMore = true }
                : Fixture.page([savedSecond]) { $0.offset = 1 }
        }

        await ended { await results.loadMore() }
        model.disappear()
        results.select(.track)

        #expect(savingBefore)
        #expect(results.filteredHits == [first, savedSecond])
        #expect(!model.rows.isSaving(second))
    }

    @Test("a saved row whose read failed stops saving once a later first page read shows it")
    func firstPageReadsTheSavedRow() async throws {
        let first = Fixture.track("t1")
        let savedFirst = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([first]) }
        let model = rig.searchModel()
        await ended { await model.submit("daft") }
        let results = try #require(model.results)
        await rig.search.onSearch { _ in .failure(.refused(.server)) }
        await ended { await model.rows.save(first) }
        let savingBefore = model.rows.isSaving(first)
        await rig.search.onSearch { _ in Fixture.page([savedFirst]) }

        await ended { await results.reload() }
        model.disappear()

        #expect(savingBefore)
        #expect(results.plainResults == [savedFirst])
        #expect(!model.rows.isSaving(first))
    }
}
