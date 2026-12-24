import AltuneAPI

extension WireMapping {
    static func libraryTrack(_ wire: Wire.TrackDTO) -> LibraryTrack {
        LibraryTrack(id: TrackID(wire.id), title: wire.title) {
            $0.artist = wire.artist
            $0.album = wire.album
            $0.durationSeconds = wire.durationSeconds.map { Int($0.rounded(.down)) }
            $0.status = status(wire.acquisitionStatus)
        }
    }
}
