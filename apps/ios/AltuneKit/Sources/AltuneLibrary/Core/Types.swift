import Foundation

/// An unknown status from the server arrives as `pending` (see `EnumRules`), so the row reads
/// "Downloading…" and the list looks again.
public enum AcquisitionStatus: Equatable, Sendable {
    case pending
    case ready
    case failed
}

public struct LibraryEntry: Equatable, Hashable, Sendable, Identifiable {
    public let id: String
    public let title: String
    public let artist: String
    public let album: String?
    public let artworkURL: URL?
    public let durationSeconds: Int?
    public let status: AcquisitionStatus

    public init(
        id: String,
        title: String,
        artist: String,
        album: String? = nil,
        artworkURL: URL? = nil,
        durationSeconds: Int? = nil,
        status: AcquisitionStatus = .ready
    ) {
        self.id = id
        self.title = title
        self.artist = artist
        self.album = album
        self.artworkURL = artworkURL
        self.durationSeconds = durationSeconds
        self.status = status
    }
}

public struct TrackPage: Equatable, Sendable {
    public let items: [LibraryEntry]
    public let total: Int
    public let offset: Int
    public let hasMore: Bool

    public init(items: [LibraryEntry], total: Int, offset: Int, hasMore: Bool) {
        self.items = items
        self.total = total
        self.offset = offset
        self.hasMore = hasMore
    }
}

public struct AlbumGroup: Equatable, Sendable, Identifiable {
    public let key: String
    public let identityKey: String
    public let album: String
    public let artist: String
    public let artworkURL: URL?
    public let year: Int?
    public let trackCount: Int

    public var id: String { key }

    public init(
        key: String,
        identityKey: String,
        album: String,
        artist: String,
        artworkURL: URL? = nil,
        year: Int? = nil,
        trackCount: Int
    ) {
        self.key = key
        self.identityKey = identityKey
        self.album = album
        self.artist = artist
        self.artworkURL = artworkURL
        self.year = year
        self.trackCount = trackCount
    }
}

public struct ArtistGroup: Equatable, Sendable, Identifiable {
    public let key: String
    public let identityKey: String
    public let artist: String
    public let artworkURL: URL?
    public let trackCount: Int

    public var id: String { key }

    public init(
        key: String,
        identityKey: String,
        artist: String,
        artworkURL: URL? = nil,
        trackCount: Int
    ) {
        self.key = key
        self.identityKey = identityKey
        self.artist = artist
        self.artworkURL = artworkURL
        self.trackCount = trackCount
    }
}

public struct GroupPage<Group: Equatable & Sendable>: Equatable, Sendable {
    public let items: [Group]
    public let total: Int

    public init(items: [Group], total: Int) {
        self.items = items
        self.total = total
    }
}

public struct Playlist: Equatable, Sendable, Identifiable {
    public let id: String
    public let name: String
    public let trackCount: Int
    public let artworkURLs: [URL]

    public init(id: String, name: String, trackCount: Int, artworkURLs: [URL] = []) {
        self.id = id
        self.name = name
        self.trackCount = trackCount
        self.artworkURLs = artworkURLs
    }
}

public struct PlaylistDetail: Equatable, Sendable {
    public let playlist: Playlist
    public let totalDurationSeconds: Int
    public let tracks: [LibraryEntry]

    public init(playlist: Playlist, totalDurationSeconds: Int, tracks: [LibraryEntry]) {
        self.playlist = playlist
        self.totalDurationSeconds = totalDurationSeconds
        self.tracks = tracks
    }
}

public struct AddOutcome: Equatable, Sendable {
    public let added: Int
    public let skipped: Int

    public init(added: Int, skipped: Int) {
        self.added = added
        self.skipped = skipped
    }
}

/// The artist a featuring page is about, as the track row's link carries it.
public struct FeaturedArtist: Equatable, Hashable, Sendable {
    public let name: String
    public let mbid: String?
    public let deezerID: Int?

    public init(name: String, mbid: String? = nil, deezerID: Int? = nil) {
        self.name = name
        self.mbid = mbid
        self.deezerID = deezerID
    }

    /// A link with no name and no id cannot be asked about.
    public var isIdentified: Bool {
        !name.isEmpty || mbid != nil || deezerID != nil
    }
}

public struct FeaturingList: Equatable, Sendable {
    public let items: [LibraryEntry]
    public let total: Int

    public init(items: [LibraryEntry], total: Int) {
        self.items = items
        self.total = total
    }
}

public struct BackfillPage: Equatable, Sendable {
    public let scanned: Int
    public let updated: Int
    public let truncated: Bool
    public let nextOffset: Int

    public init(scanned: Int, updated: Int, truncated: Bool, nextOffset: Int) {
        self.scanned = scanned
        self.updated = updated
        self.truncated = truncated
        self.nextOffset = nextOffset
    }
}
