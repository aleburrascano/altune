public enum LibraryChip: String, CaseIterable, Equatable, Sendable {
    case playlists
    case tracks
    case albums
    case artists

    public var label: String {
        switch self {
        case .playlists: return "Playlists"
        case .tracks: return "Tracks"
        case .albums: return "Albums"
        case .artists: return "Artists"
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

/// The `sort` values the server accepts. The server owns the order; the client only names it.
public enum LibrarySort: String, Equatable, Sendable {
    case recent
    case alphabetical = "az"
    case year

    public var label: String {
        switch self {
        case .recent: return "Recent"
        case .alphabetical: return "A\u{2013}Z"
        case .year: return "Year"
        }
    }
}

public enum LibraryText {
    public static let minimumQueryLength = 2
    public static let maximumQueryLength = 100

    /// The text sent as `q`: empty when it is too short for the server to search on.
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
