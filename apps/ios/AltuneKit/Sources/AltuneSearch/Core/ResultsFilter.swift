public enum ResultsFilter: Equatable, Hashable, Sendable, CaseIterable {
    case all
    case track
    case album
    case artist
    case unreleased

    public static let sectionPreviewCount = 5
    public static let unreleasedPreviewCount = 3

    public var title: String {
        switch self {
        case .all:
            return "All"
        case .track:
            return "Tracks"
        case .album:
            return "Albums"
        case .artist:
            return "Artists"
        case .unreleased:
            return "Unreleased"
        }
    }

    public var kind: HitKind? {
        switch self {
        case .track:
            return .track
        case .album:
            return .album
        case .artist:
            return .artist
        case .all, .unreleased:
            return nil
        }
    }

    public init?(kind: HitKind) {
        switch kind {
        case .track:
            self = .track
        case .album:
            self = .album
        case .artist:
            self = .artist
        case .other:
            return nil
        }
    }
}

extension HitSection {
    public var seeAllFilter: ResultsFilter? {
        guard let filter = ResultsFilter(kind: kind),
            hasMore || items.count > ResultsFilter.sectionPreviewCount
        else { return nil }
        return filter
    }
}
