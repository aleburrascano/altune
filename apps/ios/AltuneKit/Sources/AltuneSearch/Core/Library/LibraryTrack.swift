package struct LibraryTrack: Equatable, Sendable {
    public let id: TrackID
    let title: String
    let artist: String
    let album: String?
    let durationSeconds: Int?
    let status: OwnedStatus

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
    static let pageSize = 100
    static let maximumShown = 2000

    package let items: [LibraryTrack]
    package let total: Int

    package init(items: [LibraryTrack], total: Int) {
        self.items = items
        self.total = total
    }

    package var hasMore: Bool {
        items.count < min(total, Self.maximumShown)
    }

    package var nextPage: LibraryPageRequest? {
        guard hasMore else { return nil }
        let limit = min(Self.pageSize, Self.maximumShown - items.count)
        return LibraryPageRequest(offset: items.count, limit: limit)
    }

    package func adding(_ next: LibraryTrackPage) -> LibraryTrackPage {
        LibraryTrackPage(items: items + next.items, total: next.total)
    }
}

package struct LibraryPageRequest: Equatable, Sendable {
    package let offset: Int
    package let limit: Int

    package init(offset: Int, limit: Int) {
        self.offset = offset
        self.limit = limit
    }

    package static func rereading(_ shown: LibraryTrackPage?) -> LibraryPageRequest {
        let count = shown?.items.count ?? 0
        return LibraryPageRequest(
            offset: 0,
            limit: min(LibraryTrackPage.maximumShown, max(LibraryTrackPage.pageSize, count)))
    }
}

package struct SavedTrack: Equatable, Sendable {
    public let id: TrackID
    package let status: OwnedStatus

    package init(id: TrackID, status: OwnedStatus) {
        self.id = id
        self.status = status
    }
}

package enum LibraryFilter: Equatable, Hashable, Sendable {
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

    package var subject: FailureSubject {
        switch self {
        case .album(let identityKey), .artist(let identityKey): .identity(identityKey)
        }
    }
}
