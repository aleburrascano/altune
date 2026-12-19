import AltuneStrings

public struct SearchPage: Equatable, Sendable {
    public let query: String
    public let offset: Int
    public let hasMore: Bool
    public let isPartial: Bool
    public let searchID: SearchID?
    package let correctedQuery: String?
    package let originalQuery: String?
    public let topResult: Hit?
    public let sections: [HitSection]
    public let results: [Hit]

    package init(
        query: String,
        offset: Int = 0,
        hasMore: Bool = false,
        isPartial: Bool = false,
        searchID: SearchID? = nil,
        correctedQuery: String? = nil,
        originalQuery: String? = nil,
        topResult: Hit? = nil,
        sections: [HitSection] = [],
        results: [Hit] = []
    ) {
        self.query = query
        self.offset = offset
        self.hasMore = hasMore
        self.isPartial = isPartial
        self.searchID = searchID
        self.correctedQuery = correctedQuery
        self.originalQuery = originalQuery
        self.topResult = topResult
        self.sections = sections
        self.results = results
    }
}

extension SearchPage {
    public var partialNotice: String? {
        isPartial ? Strings.Search.Results.Partial.failed : nil
    }

    package func isTop(_ hit: Hit) -> Bool {
        let top = topResult?.resultSignature
        return top != nil && top == hit.resultSignature
    }

    package var trackedID: SearchID? {
        searchID.flatMap { $0.value.isEmpty ? nil : $0 }
    }

    package var shownHits: [Hit] {
        results + (topResult.map { [$0] } ?? []) + sections.flatMap(\.items)
    }

    package func shows(_ key: SaveKey) -> Bool {
        shownHits.contains { $0.saveKey == key }
    }

    package var isAcquiring: Bool {
        shownHits.anyAcquiring
    }

    package var plainResults: [Hit] {
        sections.isEmpty && topResult == nil ? results : []
    }
}

extension Array where Element == SearchPage {
    package var anyAcquiring: Bool {
        contains { $0.isAcquiring }
    }
}
