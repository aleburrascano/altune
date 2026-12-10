public enum DetailKind: String, Equatable, Hashable, Sendable {
    case track
    case album
    case artist

    public var hitKind: HitKind {
        switch self {
        case .track:
            return .track
        case .album:
            return .album
        case .artist:
            return .artist
        }
    }

    public var singularTitle: String {
        hitKind.singularTitle
    }
}

public struct DetailTarget: Equatable, Hashable, Sendable {
    public let kind: DetailKind
    public let source: HitSource
    public let query: String
    /// The search the person came from, as the web app's `sid` link parameter: plays on the
    /// page name it in their listen events.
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
        case .other:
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

    public var isResolvable: Bool {
        !source.provider.isEmpty && !source.externalID.isEmpty
            && SearchQuery.isSearchable(query)
    }

    public func matches(_ hit: Hit) -> Bool {
        hit.kind == kind.hitKind && hit.sources.contains(source)
    }
}
