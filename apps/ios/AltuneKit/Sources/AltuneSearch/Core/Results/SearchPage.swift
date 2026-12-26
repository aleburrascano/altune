import AltuneStrings

public struct SearchPage: Equatable, Sendable {
    let query: String
    package var offset: Int = 0
    package var hasMore: Bool = false
    package var isPartial: Bool = false
    public package(set) var searchID: SearchID?
    package var correctedQuery: String?
    package var originalQuery: String?
    public package(set) var topResult: Hit?
    public package(set) var sections: [HitSection] = []
    public package(set) var results: [Hit] = []

    package init(query: String, _ fill: (inout Self) -> Void = { _ in }) {
        self.query = query
        fill(&self)
    }
}

extension SearchPage {
    package static func found(
        query: String,
        searchID: SearchID?,
        top: Hit?,
        sections: [HitSection],
        kinds: [HitKind]
    ) -> SearchPage {
        let wanted = { (kind: HitKind) in kinds.isEmpty || kinds.contains(kind) }
        let kept = sections.filter { wanted($0.kind) }
        let shownTop = top.flatMap { wanted($0.kind) ? $0 : nil }
        return SearchPage(query: query) {
            $0.searchID = searchID
            $0.topResult = shownTop
            $0.sections = kept
            $0.results = (shownTop.map { [$0] } ?? []) + kept.flatMap(\.items)
        }
    }
}

extension SearchPage {
    package var failureSubject: FailureSubject? {
        searchID.map(FailureSubject.search)
    }

    public var partialNotice: String? {
        isPartial ? Strings.Search.Results.Partial.failed : nil
    }

    package func isTop(_ hit: Hit) -> Bool {
        let top = topResult?.resultSignature
        return top != nil && top == hit.resultSignature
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

extension Sequence where Element == SearchPage {
    package var allResults: [Hit] {
        flatMap(\.results)
    }
}
