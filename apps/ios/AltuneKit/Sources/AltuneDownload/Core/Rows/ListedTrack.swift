package struct ListedTrack: Equatable, Sendable {
    package let id: TrackID
    package let phase: InFlightPhase
    package let names: TrackNames

    package init(id: TrackID, phase: InFlightPhase, names: TrackNames) {
        self.id = id
        self.phase = phase
        self.names = names
    }

    func row(over track: TrackState?, failedWhenAsked: Bool) -> Row? {
        switch track {
        case nil: Row(names: names, progress: .running(phase, hasAudio: false))
        case .left: nil
        case .row(let row): next(after: row, failedWhenAsked: failedWhenAsked)
        }
    }

    private func next(after row: Row, failedWhenAsked: Bool) -> Row? {
        let names = row.names.filled(from: names)
        switch row.progress {
        case .running(let shown, let hasAudio):
            let furthest = phase.phase.rank > shown.phase.rank ? phase : shown
            return Row(names: names, progress: .running(furthest, hasAudio: hasAudio))
        case .failed:
            guard failedWhenAsked else { return nil }
            return Row(names: names, progress: .running(phase, hasAudio: row.hasAudio))
        case .completed, .done, .retrying:
            return nil
        }
    }
}
