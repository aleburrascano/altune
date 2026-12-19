import AltuneStrings

public enum ResultsFilter: Equatable, Hashable, Sendable, CaseIterable {
    case all
    case track
    case album
    case artist
    case unreleased

    public static let sectionPreviewCount = 5
    public static let unreleasedPreviewCount = 3
    package static let chipOrder: [ResultsFilter] = [.all, .album, .track, .artist]

    package static func unreleasedPreview(of all: [UnreleasedHit]) -> [UnreleasedHit] {
        Array(all.prefix(unreleasedPreviewCount))
    }

    package static func hasMoreUnreleased(than all: [UnreleasedHit]) -> Bool {
        all.count > unreleasedPreviewCount
    }

    package static func chips(
        unreleased: [UnreleasedHit]?, selected: ResultsFilter
    ) -> [ResultsFilter] {
        chips(hasUnreleased: unreleased?.isEmpty == false, selected: selected)
    }

    package func hits(from all: [Hit]) -> [Hit] {
        kind.map(all.ofKind) ?? []
    }

    package func noneFoundText(for shown: [Hit]) -> String? {
        shown.isEmpty ? kind?.noneFoundText : nil
    }

    package static func chips(hasUnreleased: Bool, selected: ResultsFilter) -> [ResultsFilter] {
        hasUnreleased || selected == .unreleased ? chipOrder + [.unreleased] : chipOrder
    }

    public var title: String {
        switch self {
        case .all:
            return Strings.Search.Filter.All.title
        case .track:
            return HitKind.track.pluralTitle
        case .album:
            return HitKind.album.pluralTitle
        case .artist:
            return HitKind.artist.pluralTitle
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
    public var previewItems: [Hit] {
        Array(items.prefix(ResultsFilter.sectionPreviewCount))
    }

    public var seeAllFilter: ResultsFilter? {
        guard let filter = ResultsFilter(kind: kind),
            hasMore || items.count > ResultsFilter.sectionPreviewCount
        else { return nil }
        return filter
    }
}
