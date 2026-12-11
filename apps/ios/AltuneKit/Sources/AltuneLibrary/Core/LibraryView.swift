import AltuneStrings

public enum LibraryChip: String, CaseIterable, Equatable, Sendable {
    case playlists
    case tracks
    case albums
    case artists

    public var label: String {
        switch self {
        case .playlists: return Strings.Library.Chip.Playlists.title
        case .tracks: return Strings.Library.Chip.Tracks.title
        case .albums: return Strings.Library.Chip.Albums.title
        case .artists: return Strings.Library.Chip.Artists.title
        }
    }

    public var sortOptions: [LibrarySort] {
        switch self {
        case .playlists, .artists: return [.recent, .alphabetical]
        case .tracks, .albums: return [.recent, .alphabetical, .year]
        }
    }

    public var defaultSort: LibrarySort {
        switch self {
        case .albums, .artists: return .alphabetical
        case .playlists, .tracks: return .recent
        }
    }
}

public enum LibrarySort: String, Equatable, Sendable {
    case recent
    case alphabetical = "az"
    case year

    public var label: String {
        switch self {
        case .recent: return Strings.Library.Sort.Recent.title
        case .alphabetical: return Strings.Library.Sort.Alphabetical.title
        case .year: return Strings.Library.Sort.Year.title
        }
    }
}

public enum LibraryText {
    public static let minimumQueryLength = 2
    public static let maximumQueryLength = 100

    public static func searchable(_ raw: String) -> String {
        let trimmed = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        guard trimmed.count >= minimumQueryLength else { return "" }
        return String(trimmed.prefix(maximumQueryLength))
    }
}

public enum TrackScope: Equatable, Hashable, Sendable {
    case all
    case album(identityKey: String)
    case artist(identityKey: String)
}

public struct PageRequest: Equatable, Sendable {
    public static let pageSize = 50

    public let query: String
    public let sort: LibrarySort?
    public let offset: Int
    public let limit: Int

    public init(
        query: String = "",
        sort: LibrarySort? = nil,
        offset: Int = 0,
        limit: Int = PageRequest.pageSize
    ) {
        self.query = query
        self.sort = sort
        self.offset = offset
        self.limit = limit
    }
}

public struct PlaylistListRequest: Equatable, Sendable {
    public let sort: LibrarySort
    public let offset: Int
    public let limit: Int

    public init(sort: LibrarySort = .recent, offset: Int = 0, limit: Int = PageRequest.pageSize) {
        self.sort = sort
        self.offset = offset
        self.limit = limit
    }
}
