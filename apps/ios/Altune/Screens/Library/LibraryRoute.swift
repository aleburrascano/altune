import AltuneLibrary
import AltuneTelemetry
import Foundation

struct GroupTarget: Hashable {
    let identityKey: String
    let title: String
    let line: String?
    let artworkURL: URL?

    init(_ link: GroupLink) {
        identityKey = link.identityKey
        title = link.title
        line = link.subtitle
        artworkURL = link.artworkURL
    }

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

    var screen: Screen {
        switch self {
        case .playlist: .libraryPlaylist
        case .album: .libraryAlbum
        case .artist: .libraryArtist
        }
    }
}
