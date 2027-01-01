package struct SearchRequest: Equatable, Sendable {
    package let query: Query
    package let kinds: [HitKind]

    package init(query: Query, kinds: [HitKind] = []) {
        self.query = query
        self.kinds = kinds
    }

    package static func topMatch(_ query: Query) -> SearchRequest {
        SearchRequest(query: query, kinds: [.artist, .track])
    }
}
