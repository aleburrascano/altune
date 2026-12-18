import AltuneAPI

extension WireMapping {
    static func libraryTrack(_ wire: Wire.TrackDTO) -> LibraryTrack {
        LibraryTrack(
            id: TrackID(wire.id),
            title: wire.title,
            artist: wire.artist,
            album: wire.album,
            durationSeconds: wire.durationSeconds.map { Int($0.rounded(.down)) },
            status: status(wire.acquisitionStatus)
        )
    }
}
