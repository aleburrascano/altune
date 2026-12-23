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
    let searchID: SearchID?

    package init(kind: DetailKind, source: HitSource, query: Query?, searchID: SearchID? = nil) {
        self.kind = kind
        self.source = source
        self.query = query
        self.searchID = searchID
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
        self.init(
            kind: kind, source: source, query: SearchQuery.query(recovery),
            searchID: searchID)
    }

    func matches(_ hit: Hit) -> Bool {
        hit.kind == kind.hitKind && hit.sources.contains(source)
    }
}
