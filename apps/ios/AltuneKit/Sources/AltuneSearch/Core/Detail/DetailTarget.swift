public enum DetailKind: String, Equatable, Hashable, Sendable {
    case track
    case album
    case artist

    package var hitKind: HitKind {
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
    public let source: HitSource
    public let query: String
    public let searchID: SearchID?

    public init(kind: DetailKind, source: HitSource, query: String, searchID: SearchID? = nil) {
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
        guard let source = hit.sources.first(where: { !$0.externalID.value.isEmpty }) else {
            return nil
        }
        let recovery = hit.subtitle.map { "\(hit.title) \($0)" } ?? hit.title
        self.init(
            kind: kind, source: source, query: SearchQuery.committable(recovery),
            searchID: searchID.flatMap { $0.value.isEmpty ? nil : $0 })
    }

    package var isResolvable: Bool {
        !source.provider.isEmpty && !source.externalID.value.isEmpty
            && SearchQuery.isSearchable(query)
    }

    package func matches(_ hit: Hit) -> Bool {
        hit.kind == kind.hitKind && hit.sources.contains(source)
    }
}
