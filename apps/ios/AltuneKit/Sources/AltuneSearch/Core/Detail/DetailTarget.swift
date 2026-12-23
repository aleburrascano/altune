public enum DetailKind: Equatable, Hashable, Sendable {
    case track
    case album
    case artist

    var hitKind: HitKind {
        switch self {
        case .track:
            return .track
        case .album:
            return .album
        case .artist:
            return .artist
        }
    }
}

public struct DetailTarget: Equatable, Hashable, Sendable {
    public let kind: DetailKind
    let source: HitSource
    let query: Query?
    private(set) var searchID: SearchID?

    package init(kind: DetailKind, source: HitSource, query: Query?) {
        self.kind = kind
        self.source = source
        self.query = query
    }

    package func found(in searchID: SearchID?) -> DetailTarget {
        var found = self
        found.searchID = searchID
        return found
    }

    public init?(hit: Hit, searchID: SearchID? = nil) {
        let kind: DetailKind
        switch hit.kind {
        case .track:
            kind = .track
        case .album:
            kind = .album
        case .artist:
            kind = .artist
        case .playlist, .other:
            return nil
        }
        guard let source = hit.sources.first else { return nil }
        let recovery = hit.subtitle.map { "\(hit.title) \($0)" } ?? hit.title
        self.init(kind: kind, source: source, query: SearchQuery.query(recovery))
        self.searchID = searchID
    }

    func matches(_ hit: Hit) -> Bool {
        hit.kind == kind.hitKind && hit.sources.contains(source)
    }
}

extension DetailTarget {
    static let lookupLimit = 20

    package func found(in page: SearchPage) -> Hit? {
        page.results.first(where: matches)
    }

    package var lookupRequest: SearchRequest? {
        query.map {
            SearchRequest(query: $0, limit: Self.lookupLimit) { $0.kinds = [kind.hitKind] }
        }
    }
}
