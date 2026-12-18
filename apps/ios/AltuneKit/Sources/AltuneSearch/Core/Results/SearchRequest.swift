public struct SearchRequest: Equatable, Sendable {
    public let query: String
    public let offset: Int
    package let limit: Int
    public let searchID: String?
    package let kinds: [HitKind]

    package init(
        query: String,
        offset: Int = 0,
        limit: Int,
        searchID: String? = nil,
        kinds: [HitKind] = []
    ) {
        self.query = query
        self.offset = offset
        self.limit = limit
        self.searchID = searchID
        self.kinds = kinds
    }
}
