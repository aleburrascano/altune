import AltuneStrings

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
            return Strings.Search.Filter.All.title
        case .track:
            return Strings.Library.Chip.Tracks.title
        case .album:
            return Strings.Library.Chip.Albums.title
        case .artist:
            return Strings.Library.Chip.Artists.title
        case .unreleased:
            return Strings.Search.Unreleased.title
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

    package init?(kind: HitKind) {
        switch kind {
        case .track:
            self = .track
        case .album:
            self = .album
        case .artist:
            self = .artist
        case .playlist, .other:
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
