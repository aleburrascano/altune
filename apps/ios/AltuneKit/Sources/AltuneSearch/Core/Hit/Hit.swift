import AltuneShared
import AltuneStrings
import Foundation

public struct Hit: Equatable, Sendable {
    public let kind: HitKind
    public let title: String
    package var subtitle: String?
    public package(set) var imageURL: URL?
    package var identityKey: IdentityKey?
    package var favoriteKey: FavoriteKey?
    public package(set) var sources: [HitSource] = []
    package var year: Int?
    package var durationSeconds: Int?
    package var explicit: Bool?
    package var album: String?
    package var isrc: ISRC?
    package var genre: String?
    package var mbid: MBID?
    package var trackNumber: Int?
    package var previewURL: URL?
    package var featuredArtists: [String] = []
    package var trackCount: Int?
    package var recordType: RecordType = .unknown
    package var ownership: Ownership?
    package var ownedCount: Int?
    public package(set) var resultSignature: ResultSignature?
    public package(set) var confidence: Confidence?

    package init(kind: HitKind, title: String, _ fill: (inout Self) -> Void = { _ in }) {
        self.kind = kind
        self.title = title
        fill(&self)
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
        return PlayTrack(trackID: ownership.trackID, title: title) {
            $0.artist = subtitle
            $0.artworkURL = imageURL
            $0.durationSeconds = durationSeconds
            $0.resultSignature = resultSignature
        }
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

    package static func keepsPolling(hit: Hit?, rows: [Hit]?) -> Bool {
        (hit.map { [$0] } ?? []).anyAcquiring || (rows ?? []).anyAcquiring
    }

    var playableTracks: [PlayTrack] {
        compactMap(\.playableTrack)
    }

    func ofKind(_ kind: HitKind) -> [Hit] {
        filter { $0.kind == kind }
    }
}

extension Hit {
    public var offersWrongAlbumReport: Bool {
        album != nil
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

extension Hit {
    var favoriteSource: HitSource? {
        sources.first
    }
}
