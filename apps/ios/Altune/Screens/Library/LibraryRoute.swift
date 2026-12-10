import AltuneLibrary
import Foundation

/// The album or artist a Library page lists tracks for. `identityKey` is what the server is asked
/// with; the rest is what the page shows while it loads.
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
}
