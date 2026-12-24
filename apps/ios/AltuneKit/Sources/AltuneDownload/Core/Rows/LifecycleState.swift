package enum PastEnd: Equatable, Sendable {
    case ready
    case failed
}

package enum TrackState: Equatable, Sendable {
    case row(Row)
    case left(ended: PastEnd)

    package var row: Row? {
        switch self {
        case .row(let row): row
        case .left: nil
        }
    }

    var hasAudio: Bool {
        switch self {
        case .row(let row): row.hasAudio
        case .left(let ended): ended == .ready
        }
    }
}

package struct LifecycleState: Equatable, Sendable {
    package struct Track: Equatable, Sendable {
        package let id: TrackID
        package let state: TrackState

        package init(id: TrackID, state: TrackState) {
            self.id = id
            self.state = state
        }
    }

    package static let empty = LifecycleState(tracks: [])

    package private(set) var tracks: [Track]

    package init(tracks: [Track]) {
        self.tracks = tracks
    }

    package func row(_ id: TrackID) -> Row? {
        self[id]?.row
    }

    subscript(id: TrackID) -> TrackState? {
        tracks.first { $0.id == id }?.state
    }

    func ids(where matches: (TrackState) -> Bool) -> [TrackID] {
        tracks.filter { matches($0.state) }.map(\.id)
    }

    func setting(_ row: Row, for id: TrackID) -> LifecycleState {
        var next = self
        let track = Track(id: id, state: .row(row))
        if let index = tracks.firstIndex(where: { $0.id == id && $0.state.row != nil }) {
            next.tracks[index] = track
        } else {
            next = without([id])
            next.tracks.append(track)
        }
        return next
    }

    func without(_ ids: [TrackID]) -> LifecycleState {
        let removed = Set(ids)
        return LifecycleState(tracks: tracks.filter { !removed.contains($0.id) })
    }

    func leaving(_ ids: [TrackID]) -> LifecycleState {
        let past = ids.map { id in
            Track(id: id, state: .left(ended: self[id]?.hasAudio == true ? .ready : .failed))
        }
        return LifecycleState(tracks: without(ids).tracks + past)
    }
}
