import Foundation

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
    public let addedAt: Date?
    public let albumArtist: String?
    public let albumIdentityKey: String?
    public let artistIdentityKey: String?

    public init(
        id: String,
        title: String,
        artist: String,
        album: String? = nil,
        artworkURL: URL? = nil,
        durationSeconds: Int? = nil,
        status: AcquisitionStatus = .ready,
        addedAt: Date? = nil,
        albumArtist: String? = nil,
        albumIdentityKey: String? = nil,
        artistIdentityKey: String? = nil
    ) {
        self.id = id
        self.title = title
        self.artist = artist
        self.album = album
        self.artworkURL = artworkURL
        self.durationSeconds = durationSeconds
        self.status = status
        self.addedAt = addedAt
        self.albumArtist = albumArtist
        self.albumIdentityKey = albumIdentityKey
        self.artistIdentityKey = artistIdentityKey
    }
}

public struct TrackFacts: Equatable, Sendable {
    public let completedAt: Date
    public let measuredSeconds: Double?
    public let targetSeconds: Double?
    public let codec: String?
    public let kbps: Int?
    public let storedBytes: Int?

    public init(
        completedAt: Date,
        measuredSeconds: Double? = nil,
        targetSeconds: Double? = nil,
        codec: String? = nil,
        kbps: Int? = nil,
        storedBytes: Int? = nil
    ) {
        self.completedAt = completedAt
        self.measuredSeconds = measuredSeconds
        self.targetSeconds = targetSeconds
        self.codec = codec
        self.kbps = kbps
        self.storedBytes = storedBytes
    }
}

public struct GroupLink: Equatable, Hashable, Sendable {
    public let identityKey: String
    public let title: String
    public let subtitle: String?
    public let artworkURL: URL?

    public init(
        identityKey: String,
        title: String,
        subtitle: String? = nil,
        artworkURL: URL? = nil
    ) {
        self.identityKey = identityKey
        self.title = title
        self.subtitle = subtitle
        self.artworkURL = artworkURL
    }
}

extension LibraryEntry {
    public var albumLink: GroupLink? {
        guard let key = albumIdentityKey, !key.isEmpty, let album else { return nil }
        return GroupLink(
            identityKey: key, title: album, subtitle: albumArtist, artworkURL: artworkURL)
    }

    public var artistLink: GroupLink? {
        guard let key = artistIdentityKey, !key.isEmpty else { return nil }
        return GroupLink(identityKey: key, title: artist)
    }

    public func albumLink(outside scope: TrackScope) -> GroupLink? {
        guard let link = albumLink, scope != .album(identityKey: link.identityKey) else {
            return nil
        }
        return link
    }

    public func artistLink(outside scope: TrackScope) -> GroupLink? {
        guard let link = artistLink, scope != .artist(identityKey: link.identityKey) else {
            return nil
        }
        return link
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
    public let createdAt: Date?
    public let updatedAt: Date?

    public init(
        id: String,
        name: String,
        trackCount: Int,
        artworkURLs: [URL] = [],
        createdAt: Date? = nil,
        updatedAt: Date? = nil
    ) {
        self.id = id
        self.name = name
        self.trackCount = trackCount
        self.artworkURLs = artworkURLs
        self.createdAt = createdAt
        self.updatedAt = updatedAt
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

public struct FeaturedArtist: Equatable, Hashable, Sendable {
    public let name: String
    public let mbid: String?
    public let deezerID: Int?

    public init(name: String, mbid: String? = nil, deezerID: Int? = nil) {
        self.name = name
        self.mbid = mbid
        self.deezerID = deezerID
    }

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
