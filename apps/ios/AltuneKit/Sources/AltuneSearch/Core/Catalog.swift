import Foundation

public enum SuggestionKind: Equatable, Sendable {
    case artist
    case track
    case album
    case query
    case other
}

public struct Suggestion: Equatable, Sendable {
    public let text: String
    public let kind: SuggestionKind

    package init(text: String, kind: SuggestionKind) {
        self.text = text
        self.kind = kind
    }
}

public struct HistoryEntry: Equatable, Sendable {
    public let query: String
    package let executedAt: String

    package init(query: String, executedAt: String) {
        self.query = query
        self.executedAt = executedAt
    }
}

public struct FavoriteEntry: Equatable, Sendable {
    public let key: String
    public let kind: HitKind
    public let title: String
    public let subtitle: String?
    public let imageURL: URL?
    public let source: HitSource?
    public let section: FavoriteSection?

    package init(
        key: String,
        kind: HitKind,
        title: String,
        subtitle: String?,
        imageURL: URL?,
        source: HitSource? = nil,
        section: FavoriteSection? = nil
    ) {
        self.key = key
        self.kind = kind
        self.title = title
        self.subtitle = subtitle
        self.imageURL = imageURL
        self.source = source
        self.section = section ?? FavoriteSection(kind)
    }
}

public struct FavoriteList: Equatable, Sendable {
    public let entries: [FavoriteEntry]
    public let total: Int

    package init(entries: [FavoriteEntry], total: Int) {
        self.entries = entries
        self.total = total
    }
}

public struct FavoriteRef: Equatable, Sendable {
    public let kind: HitKind
    public let title: String
    public let subtitle: String?
    public let imageURL: URL?
    public let source: HitSource?
    public let section: FavoriteSection?

    package init(
        kind: HitKind,
        title: String,
        subtitle: String?,
        imageURL: URL?,
        source: HitSource? = nil,
        section: FavoriteSection? = nil
    ) {
        self.kind = kind
        self.title = title
        self.subtitle = subtitle
        self.imageURL = imageURL
        self.source = source
        self.section = section ?? FavoriteSection(kind)
    }

    package init(_ entry: FavoriteEntry) {
        self.init(
            kind: entry.kind, title: entry.title, subtitle: entry.subtitle,
            imageURL: entry.imageURL, source: entry.source, section: entry.section)
    }

    var wireKind: String {
        section?.rawValue ?? kind.rawValue
    }
}

public enum ProviderOutcome: Equatable, Sendable {
    case answered
    case pending
    case failed
}

public struct HitList: Equatable, Sendable {
    package static let unserved = HitList(items: [], outcome: .failed)

    public let items: [Hit]
    public let outcome: ProviderOutcome

    package init(items: [Hit], outcome: ProviderOutcome = .answered) {
        self.items = items
        self.outcome = outcome
    }
}

public struct ArtistContent: Equatable, Sendable {
    public let topTracks: HitList
    public let albums: HitList

    package init(topTracks: HitList, albums: HitList) {
        self.topTracks = topTracks
        self.albums = albums
    }
}

public struct UnreleasedVersion: Equatable, Sendable {
    public let title: String
    public let label: String?
    public let quality: String?

    package init(title: String, label: String? = nil, quality: String? = nil) {
        self.title = title
        self.label = label
        self.quality = quality
    }
}

public struct UnreleasedHit: Equatable, Sendable {
    public let identityKey: String
    public let title: String
    public let artistName: String?
    public let coverURL: URL?
    package let releaseDate: String?
    public let quality: String?
    public let versions: [UnreleasedVersion]
    public let openURL: URL?
    package let openHost: String?
    package let offStreaming: Bool
    public let geniusURL: URL?
    package let bestVersionTitle: String?
    package let audioLinks: [HitSource]
    package let ownership: Ownership?

    package init(
        identityKey: String,
        title: String,
        artistName: String? = nil,
        coverURL: URL? = nil,
        releaseDate: String? = nil,
        quality: String? = nil,
        versions: [UnreleasedVersion] = [],
        openURL: URL? = nil,
        openHost: String? = nil,
        offStreaming: Bool = false,
        geniusURL: URL? = nil,
        bestVersionTitle: String? = nil,
        audioLinks: [HitSource] = [],
        ownership: Ownership? = nil
    ) {
        self.geniusURL = geniusURL
        self.bestVersionTitle = bestVersionTitle
        self.audioLinks = audioLinks
        self.ownership = ownership
        self.identityKey = identityKey
        self.title = title
        self.artistName = artistName
        self.coverURL = coverURL
        self.releaseDate = releaseDate
        self.quality = quality
        self.versions = versions
        self.openURL = openURL
        self.openHost = openHost
        self.offStreaming = offStreaming
    }

    package var versionCount: Int {
        versions.count
    }
}

public struct UnreleasedList: Equatable, Sendable {
    public let items: [UnreleasedHit]
    public let isPending: Bool

    package init(items: [UnreleasedHit], isPending: Bool) {
        self.items = items
        self.isPending = isPending
    }
}

public struct LibraryTrack: Equatable, Sendable {
    public let id: String
    public let title: String
    public let artist: String
    public let album: String?
    public let durationSeconds: Int?
    public let status: OwnedStatus

    package init(
        id: String,
        title: String,
        artist: String,
        album: String?,
        durationSeconds: Int?,
        status: OwnedStatus
    ) {
        self.id = id
        self.title = title
        self.artist = artist
        self.album = album
        self.durationSeconds = durationSeconds
        self.status = status
    }
}

public struct LibraryTrackPage: Equatable, Sendable {
    public let items: [LibraryTrack]
    public let total: Int
    public let hasMore: Bool

    package init(items: [LibraryTrack], total: Int, hasMore: Bool) {
        self.items = items
        self.total = total
        self.hasMore = hasMore
    }
}

public struct SavedTrack: Equatable, Sendable {
    public let id: String
    public let status: OwnedStatus

    package init(id: String, status: OwnedStatus) {
        self.id = id
        self.status = status
    }
}

public enum LibraryFilter: Equatable, Hashable, Sendable {
    case album(identityKey: String)
    case artist(identityKey: String)
}
