import Foundation

public struct Hit: Equatable, Sendable {
    public let kind: HitKind
    public let title: String
    package let subtitle: String?
    public let imageURL: URL?
    package let identityKey: IdentityKey?
    package let favoriteKey: FavoriteKey?
    public let sources: [HitSource]
    package let year: Int?
    package let durationSeconds: Int?
    package let explicit: Bool?
    package let album: String?
    package let isrc: String?
    package let genre: String?
    package let mbid: String?
    package let trackNumber: Int?
    package let previewURL: URL?
    package let featuredArtists: [String]
    package let trackCount: Int?
    package let recordType: RecordType
    package let ownership: Ownership?
    package let ownedCount: Int?
    public let resultSignature: ResultSignature?
    public let confidence: Confidence?

    package init(
        kind: HitKind,
        title: String,
        subtitle: String? = nil,
        imageURL: URL? = nil,
        identityKey: IdentityKey? = nil,
        favoriteKey: FavoriteKey? = nil,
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
        resultSignature: ResultSignature? = nil,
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
