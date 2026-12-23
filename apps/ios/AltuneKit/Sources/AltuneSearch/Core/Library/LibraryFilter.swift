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
