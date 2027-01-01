import AltuneSearch
import AltuneSearchTesting

@MainActor
protocol SearchModelSuite {
    var rig: Rig { get }
}

extension SearchModelSuite {
    func answer(with hits: [Hit]) async {
        await rig.search.onSearch { request in Fixture.page(hits, query: request.query.text) }
    }

    func searches() async -> [FakeSearchServer.Call] {
        await rig.search.log.calls.filter(\.isSearch)
    }

    nonisolated func find(_ query: Query) -> FakeSearchServer.Call {
        .search(SearchRequest(query: query))
    }
}
