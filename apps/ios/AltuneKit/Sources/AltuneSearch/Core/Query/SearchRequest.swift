package struct SearchRequest: Equatable, Sendable {
    package let query: Query
    package let offset: Int
    package let limit: Int
    let searchID: SearchID?
    package let kinds: [HitKind]

    package init(
        query: Query,
        offset: Int = 0,
        limit: Int,
        searchID: SearchID? = nil,
        kinds: [HitKind] = []
    ) {
        self.query = query
        self.offset = offset
        self.limit = limit
        self.searchID = searchID
        self.kinds = kinds
    }
}
