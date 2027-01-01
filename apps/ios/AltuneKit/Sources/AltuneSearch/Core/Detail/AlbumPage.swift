public struct AlbumPage: Equatable, Sendable {
    package let album: Hit
    package let tracks: [Hit]

    package init(album: Hit, tracks: [Hit]) {
        self.album = album
        self.tracks = tracks
    }
}
