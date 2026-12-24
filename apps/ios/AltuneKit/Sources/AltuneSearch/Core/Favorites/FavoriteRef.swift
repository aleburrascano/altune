import Foundation

public struct FavoriteRef: Equatable, Sendable {
    package let kind: HitKind
    public let title: String
    public package(set) var subtitle: String?
    public package(set) var imageURL: URL?
    package var source: HitSource?
    public package(set) var section: FavoriteSection?

    package init(kind: HitKind, title: String, _ fill: (inout Self) -> Void = { _ in }) {
        self.kind = kind
        self.title = title
        fill(&self)
        section = section ?? FavoriteSection(kind)
    }
}

extension FavoriteRef {
    public var opening: FavoriteOpening {
        let named = "\(title) \(subtitle ?? "")"
        guard let kind = section?.detailKind, let source, let query = SearchQuery.query(named)
        else {
            return .search(SearchQuery.committable(named))
        }
        return .detail(DetailTarget(kind: kind, source: source, query: query))
    }
}

public enum FavoriteOpening: Equatable, Sendable {
    case detail(DetailTarget)
    case search(String)

    public func discoverPath<Route>(from current: [Route]) -> [Route] {
        switch self {
        case .detail:
            return current
        case .search:
            return []
        }
    }
}
