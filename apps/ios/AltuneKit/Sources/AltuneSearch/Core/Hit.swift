import Foundation

public enum HitKind: String, Equatable, Hashable, Sendable {
    case track
    case album
    case artist
    case playlist
    case other
}

public enum OwnedStatus: Equatable, Sendable {
    case pending
    case ready
    case failed
    case unknown
}

public enum RecordType: Equatable, Sendable {
    case album
    case single
    case extendedPlay
    case compilation
    case unknown
}

public enum Confidence: String, Equatable, Sendable {
    case low
    case medium
    case high
}

public struct HitSource: Equatable, Hashable, Sendable {
    public let provider: String
    public let externalID: String

    public init(provider: String, externalID: String) {
        self.provider = provider
        self.externalID = externalID
    }
}

public struct Ownership: Equatable, Sendable {
    public let trackID: String
    public let status: OwnedStatus

    public init(trackID: String, status: OwnedStatus) {
        self.trackID = trackID
        self.status = status
    }
}

public struct Hit: Equatable, Sendable {
    public let kind: HitKind
    public let title: String
    public let subtitle: String?
    public let imageURL: URL?
    public let identityKey: String?
    public let favoriteKey: String
    public let sources: [HitSource]
    public let year: Int?
    public let durationSeconds: Int?
    public let explicit: Bool?
    public let album: String?
    public let isrc: String?
    public let genre: String?
    public let mbid: String?
    public let trackNumber: Int?
    public let previewURL: URL?
    public let featuredArtists: [String]
    public let trackCount: Int?
    public let recordType: RecordType
    public let ownership: Ownership?
    public let ownedCount: Int?
    public let resultSignature: String?
    public let confidence: Confidence?

    public init(
        kind: HitKind,
        title: String,
        subtitle: String? = nil,
        imageURL: URL? = nil,
        identityKey: String? = nil,
        favoriteKey: String = "",
        sources: [HitSource] = [],
        year: Int? = nil,
        durationSeconds: Int? = nil,
        explicit: Bool? = nil,
        album: String? = nil,
        isrc: String? = nil,
        genre: String? = nil,
        mbid: String? = nil,
        trackNumber: Int? = nil,
        previewURL: URL? = nil,
        featuredArtists: [String] = [],
        trackCount: Int? = nil,
        recordType: RecordType = .unknown,
        ownership: Ownership? = nil,
        ownedCount: Int? = nil,
        resultSignature: String? = nil,
        confidence: Confidence? = nil
    ) {
        self.confidence = confidence
        self.kind = kind
        self.title = title
        self.subtitle = subtitle
        self.imageURL = imageURL
        self.identityKey = identityKey
        self.favoriteKey = favoriteKey
        self.sources = sources
        self.year = year
        self.durationSeconds = durationSeconds
        self.explicit = explicit
        self.album = album
        self.isrc = isrc
        self.genre = genre
        self.mbid = mbid
        self.trackNumber = trackNumber
        self.previewURL = previewURL
        self.featuredArtists = featuredArtists
        self.trackCount = trackCount
        self.recordType = recordType
        self.ownership = ownership
        self.ownedCount = ownedCount
        self.resultSignature = resultSignature
    }
}

public struct HitSection: Equatable, Sendable {
    public let kind: HitKind
    public let hasMore: Bool
    public let items: [Hit]

    public init(kind: HitKind, hasMore: Bool, items: [Hit]) {
        self.kind = kind
        self.hasMore = hasMore
        self.items = items
    }
}

public struct SearchPage: Equatable, Sendable {
    public let query: String
    public let offset: Int
    public let hasMore: Bool
    public let total: Int
    public let isPartial: Bool
    public let searchID: String?
    public let correctedQuery: String?
    public let originalQuery: String?
    public let topResult: Hit?
    public let sections: [HitSection]
    public let results: [Hit]

    public init(
        query: String,
        offset: Int = 0,
        hasMore: Bool = false,
        total: Int? = nil,
        isPartial: Bool = false,
        searchID: String? = nil,
        correctedQuery: String? = nil,
        originalQuery: String? = nil,
        topResult: Hit? = nil,
        sections: [HitSection] = [],
        results: [Hit] = []
    ) {
        self.query = query
        self.offset = offset
        self.hasMore = hasMore
        self.total = total ?? results.count
        self.isPartial = isPartial
        self.searchID = searchID
        self.correctedQuery = correctedQuery
        self.originalQuery = originalQuery
        self.topResult = topResult
        self.sections = sections
        self.results = results
    }
}
