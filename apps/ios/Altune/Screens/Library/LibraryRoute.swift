import AltuneLibrary
import Foundation

struct GroupTarget: Hashable {
    let identityKey: String
    let title: String
    let line: String
    let artworkURL: URL?

    init(_ album: AlbumGroup) {
        identityKey = album.identityKey
        title = album.album
        line = LibraryDisplay.line(album)
        artworkURL = album.artworkURL
    }

    init(_ artist: ArtistGroup) {
        identityKey = artist.identityKey
        title = artist.artist
        line = LibraryDisplay.line(artist)
        artworkURL = artist.artworkURL
    }
}

enum LibraryRoute: Hashable {
    case playlist(String)
    case album(GroupTarget)
    case artist(GroupTarget)

    var telemetryRoute: String {
        switch self {
        case .playlist: "/library/playlists/:playlistId"
        case .album: "/library/albums/:identityKey"
        case .artist: "/library/artists/:identityKey"
        }
    }
}
