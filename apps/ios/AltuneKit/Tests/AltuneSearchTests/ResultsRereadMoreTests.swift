import AltuneSearch
import AltuneSearchTesting
import AltuneTestSupport
import Testing

enum ResultsReread: CaseIterable, Sendable {
    case lookAgain
    case reload
    case afterSave
}

@MainActor
@Suite(
    "A read again of the results settles a failed next page by what it finds",
    .timeLimit(.minutes(1)))
struct ResultsRereadMoreTests {
    let rig = Rig()

    @Test(
        "a read again clears a failed next page when no next page is left, and keeps it while one is",
        arguments: ResultsReread.allCases, [false, true])
    func readAgainSettlesAFailedNextPage(_ reread: ResultsReread, nextPageLeft: Bool) async throws {
        let hit = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([hit], hasMore: true, searchID: "s-1") }
        let model = rig.searchModel()
        await ended { await model.submit("daft") }
        let results = try #require(model.results)
        await rig.search.onSearch { request in
            guard request.offset == 0 else { return .failure(.offline) }
            return .success(Fixture.page([hit], hasMore: nextPageLeft, searchID: "s-1"))
        }
        await ended { await results.loadMore() }
        let failedBefore = results.morePages.failure != nil

        switch reread {
        case .lookAgain: await ended { await results.refresh() }
        case .reload: await ended { await results.reload() }
        case .afterSave: await ended { await results.refresh(after: hit) }
        }
        results.stopPolling()

        #expect(failedBefore)
        #expect(results.hasMorePages == nextPageLeft)
        #expect((results.morePages.failure != nil) == nextPageLeft)
        #expect(results.showsLoadMore == nextPageLeft)
    }
}
