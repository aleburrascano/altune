package struct NextPage: Equatable, Sendable {
    package let offset: Int
    package let searchID: SearchID?

    static let pageSize = 20
    static let maximumPages = 25
    static let maximumOffset = 200

    package static func after(_ pages: [SearchPage]) -> NextPage? {
        guard let last = pages.last, last.hasMore, pages.count < maximumPages,
            !last.results.isEmpty
        else { return nil }
        let offset = last.offset + last.results.count
        guard offset <= maximumOffset else { return nil }
        return NextPage(offset: offset, searchID: last.searchID)
    }

    package static func firstRequest(query: Query) -> SearchRequest {
        SearchRequest(query: query, limit: pageSize)
    }

    package static func topMatchRequest(query: Query) -> SearchRequest {
        SearchRequest(query: query, limit: 1) { $0.kinds = [.artist, .track] }
    }

    package func request(query: Query) -> SearchRequest {
        SearchRequest(query: query, limit: Self.pageSize) {
            $0.offset = offset
            $0.searchID = searchID
        }
    }

    package static func request(
        forPageAt index: Int, of pages: [SearchPage], query: Query
    ) -> SearchRequest? {
        guard index > 0 else { return firstRequest(query: query) }
        return after(Array(pages.prefix(index)))?.request(query: query)
    }
}

extension Array where Element == SearchPage {
    package func adding(_ page: SearchPage) -> [SearchPage] {
        self + [page]
    }

    package func positions(where wanted: (SearchPage) -> Bool) -> [Int] {
        indices.filter { wanted(self[$0]) }
    }

    package func refreshed(with fresh: [SearchPage], asked: Int) -> [SearchPage] {
        fresh.count == asked ? fresh + dropFirst(asked) : fresh
    }
}
