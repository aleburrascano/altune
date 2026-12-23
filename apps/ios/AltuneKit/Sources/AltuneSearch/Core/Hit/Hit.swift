import AltuneShared
import AltuneStrings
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
    let isrc: ISRC?
    let genre: String?
    let mbid: MBID?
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
        isrc: ISRC? = nil,
        genre: String? = nil,
        mbid: MBID? = nil,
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

extension Hit {
    package var saveState: SaveState {
        switch ownership?.status {
        case nil:
            return .add
        case .pending:
            return .saving
        case .ready:
            return .ready
        case .failed:
            return .failed
        case .unknown:
            return .unknown
        }
    }

    public var saveKey: SaveKey {
        SaveKey(identityKey?.value ?? favoriteKey?.value ?? "")
    }

    var isAcquiring: Bool {
        ownership?.status == .pending
    }

    package var playableTrack: PlayTrack? {
        guard let ownership, ownership.status == .ready else { return nil }
        return PlayTrack(
            trackID: ownership.trackID,
            title: title,
            artist: subtitle,
            artworkURL: imageURL,
            durationSeconds: durationSeconds,
            resultSignature: resultSignature
        )
    }

    package var canPlay: Bool {
        playableTrack != nil || (kind == .track && previewURL != nil)
    }

    public var libraryCountText: String? {
        guard kind.countsLibraryTracks, let owned = ownedCount, owned > 0 else { return nil }
        if let count = trackCount, count > 0 {
            return Strings.Search.Owned.Partial.body(owned: owned, total: count)
        }
        return Strings.Search.Owned.Count.body(count: owned)
    }
}

extension HitKind {
    fileprivate var countsLibraryTracks: Bool {
        switch self {
        case .album, .artist, .playlist, .other:
            return true
        case .track:
            return false
        }
    }
}

extension Sequence where Element == Hit {
    var anyAcquiring: Bool {
        contains { $0.isAcquiring }
    }

    var playableTracks: [PlayTrack] {
        compactMap(\.playableTrack)
    }
}

extension Hit {
    public var isRetry: Bool {
        saveState == .failed && ownership != nil
    }
}

extension Hit {
    package func saveFailure(_ failure: RequestFailure) -> String? {
        FailureMessage.text(
            failure,
            isRetry
                ? Strings.Search.Save.Retry.failed(reason:) : Strings.Search.Save.failed(reason:))
    }
}
