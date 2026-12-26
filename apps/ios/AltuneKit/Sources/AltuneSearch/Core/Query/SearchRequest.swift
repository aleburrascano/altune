package struct SearchRequest: Equatable, Sendable {
    package let query: Query
    package var offset: Int = 0
    package let limit: Int
    package var searchID: SearchID?
    package var kinds: [HitKind] = []

    package init(query: Query, limit: Int, _ fill: (inout Self) -> Void = { _ in }) {
        self.query = query
        self.limit = limit
        fill(&self)
    }

    package init(query: Query, kinds: [HitKind] = []) {
        self.query = query
        limit = 0
        self.kinds = kinds
    }
}
