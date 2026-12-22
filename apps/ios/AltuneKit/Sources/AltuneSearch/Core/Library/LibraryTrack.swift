public struct LibraryTrack: Equatable, Sendable {
    public let id: TrackID
    public let title: String
    public let artist: String
    public let album: String?
    public let durationSeconds: Int?
    public let status: OwnedStatus

    package init(
        id: TrackID,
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
    package let total: Int

    package init(items: [LibraryTrack], total: Int) {
        self.items = items
        self.total = total
    }
}

public struct SavedTrack: Equatable, Sendable {
    public let id: TrackID
    public let status: OwnedStatus

    package init(id: TrackID, status: OwnedStatus) {
        self.id = id
        self.status = status
    }
}

public enum LibraryFilter: Equatable, Hashable, Sendable {
    case album(identityKey: IdentityKey)
    case artist(identityKey: IdentityKey)
}

extension LibraryFilter {
    package var refreshWork: SearchWork {
        switch self {
        case .album: .refreshAlbumLibrary
        case .artist: .refreshArtistLibrary
        }
    }

    package var subject: String {
        switch self {
        case .album(let identityKey), .artist(let identityKey): identityKey.value
        }
    }
}
