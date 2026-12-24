package struct RunningTracks: Equatable, Sendable {
    package let tracks: [ListedTrack]
    package let partOf: Int?

    package init(tracks: [ListedTrack], partOf: Int? = nil) {
        self.tracks = tracks
        self.partOf = partOf
    }
}
