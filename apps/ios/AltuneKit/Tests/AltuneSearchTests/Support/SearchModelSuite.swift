import AltuneSearch
import AltuneSearchTesting

@MainActor
protocol SearchModelSuite {
    var rig: Rig { get }
}

extension SearchModelSuite {
    func answer(with hits: [Hit]) async {
        await rig.search.onSearch { request in Fixture.page(hits, query: request.query) }
    }

    func searches() async -> [FakeSearchServer.Call] {
        await rig.search.log.calls.filter(\.isSearch)
    }

    nonisolated func firstPage(_ query: String) -> FakeSearchServer.Call {
        .search(SearchRequest(query: query, limit: 20))
    }
}
