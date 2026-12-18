import AltuneStrings

public enum FavoriteSection: String, CaseIterable, Equatable, Hashable, Sendable {
    case artist
    case album
    case track
    case playlist

    package init?(_ kind: HitKind) {
        switch kind {
        case .artist:
            self = .artist
        case .album:
            self = .album
        case .track:
            self = .track
        case .playlist:
            self = .playlist
        case .other:
            return nil
        }
    }

    public var title: String {
        switch self {
        case .artist:
            return Strings.Favorites.Group.Artists.title
        case .album:
            return Strings.Favorites.Group.Albums.title
        case .track:
            return Strings.Favorites.Group.Tracks.title
        case .playlist:
            return Strings.Favorites.Group.Playlists.title
        }
    }

    var detailKind: DetailKind? {
        switch self {
        case .artist:
            return .artist
        case .album:
            return .album
        case .track:
            return .track
        case .playlist:
            return nil
        }
    }
}

public struct FavoriteGroup: Equatable, Sendable, Identifiable {
    public let section: FavoriteSection
    public let entries: [FavoriteEntry]

    public var id: FavoriteSection { section }
    public var title: String { section.title }

    package init(section: FavoriteSection, entries: [FavoriteEntry]) {
        self.section = section
        self.entries = entries
    }
}

public struct FavoritesView: Equatable, Sendable {
    public let total: Int
    public let groups: [FavoriteGroup]

    package init(list: FavoriteList) {
        total = list.total
        groups = FavoriteSection.allCases.compactMap { section in
            let entries = list.entries.filter { $0.section == section }
            return entries.isEmpty ? nil : FavoriteGroup(section: section, entries: entries)
        }
    }

    public var isEmpty: Bool {
        groups.isEmpty
    }

    public var countText: String {
        Strings.Favorites.Count.label(count: total)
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

extension FavoriteEntry {
    public var opening: FavoriteOpening {
        let query = SearchQuery.committable("\(title) \(subtitle ?? "")")
        guard let kind = section?.detailKind, let source else { return .search(query) }
        let target = DetailTarget(kind: kind, source: source, query: query)
        return target.isResolvable ? .detail(target) : .search(query)
    }
}

extension Hit {
    package var favoriteSource: HitSource? {
        sources.first {
            !$0.externalID.value.isEmpty && !$0.provider.isEmpty
                && $0.provider != Self.unknownProvider
        }
    }

    private static var unknownProvider: String { "unknown" }
}
