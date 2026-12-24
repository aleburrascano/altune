package struct ListedTrack: Equatable, Sendable {
    package let id: TrackID
    package let phase: InFlightPhase
    package let names: TrackNames

    package init(id: TrackID, phase: InFlightPhase, names: TrackNames) {
        self.id = id
        self.phase = phase
        self.names = names
    }
}
