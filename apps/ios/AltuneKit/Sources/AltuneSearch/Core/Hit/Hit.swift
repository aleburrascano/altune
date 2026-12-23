import Foundation

public struct Hit: Equatable, Sendable {
    public let kind: HitKind
    public let title: String
    let subtitle: String?
    public let imageURL: URL?
    let identityKey: IdentityKey?
    let favoriteKey: FavoriteKey?
    public let sources: [HitSource]
    let year: Int?
    let durationSeconds: Int?
    let explicit: Bool?
    let album: String?
    let isrc: String?
    let genre: String?
    let mbid: String?
    let trackNumber: Int?
    let previewURL: URL?
    let featuredArtists: [String]
    let trackCount: Int?
    let recordType: RecordType
    let ownership: Ownership?
    let ownedCount: Int?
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
