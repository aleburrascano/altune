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

    package var singularTitle: String {
        hitKind.singularTitle
    }
}

public struct DetailTarget: Equatable, Hashable, Sendable {
    public let kind: DetailKind
    public let source: HitSource
    public let query: String
    public let searchID: String?

    public init(kind: DetailKind, source: HitSource, query: String, searchID: String? = nil) {
        self.kind = kind
        self.source = source
        self.query = query
        self.searchID = searchID
    }

    public init?(hit: Hit, searchID: String? = nil) {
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
        guard let source = hit.sources.first(where: { !$0.externalID.isEmpty }) else {
            return nil
        }
        let recovery = hit.subtitle.map { "\(hit.title) \($0)" } ?? hit.title
        self.init(
            kind: kind, source: source, query: SearchQuery.committable(recovery),
            searchID: searchID.flatMap { $0.isEmpty ? nil : $0 })
    }

    package var isResolvable: Bool {
        !source.provider.isEmpty && !source.externalID.isEmpty
            && SearchQuery.isSearchable(query)
    }

    package func matches(_ hit: Hit) -> Bool {
        hit.kind == kind.hitKind && hit.sources.contains(source)
    }
}
