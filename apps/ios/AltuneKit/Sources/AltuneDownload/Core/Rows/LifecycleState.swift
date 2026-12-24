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
        let attempt: Attempt?

        package init(id: TrackID, state: TrackState, attempt: Attempt? = nil) {
            self.id = id
            self.state = state
            self.attempt = attempt
        }
    }

    package static let empty = LifecycleState(tracks: [])

    package private(set) var tracks: [Track]
    private var places: [TrackID: Int]

    package init(tracks: [Track]) {
        self.tracks = tracks
        places = Dictionary(
            zip(tracks.map(\.id), tracks.indices), uniquingKeysWith: { first, _ in first })
    }

    package func row(_ id: TrackID) -> Row? {
        self[id]?.row
    }

    subscript(id: TrackID) -> TrackState? {
        places[id].map { tracks[$0].state }
    }

    func attempt(of id: TrackID) -> Attempt? {
        places[id].flatMap { tracks[$0].attempt }
    }

    func noting(_ attempt: Attempt?, of id: TrackID) -> LifecycleState {
        guard let attempt, let place = places[id] else { return self }
        var next = self
        next.tracks[place] = Track(id: id, state: tracks[place].state, attempt: attempt)
        return next
    }

    var runningCount: Int {
        tracks.count { $0.state.row?.isRunning == true }
    }

    var failedIDs: [TrackID] {
        ids { $0.row?.phase == .failed }
    }

    func ids(where matches: (TrackState) -> Bool) -> [TrackID] {
        tracks.filter { matches($0.state) }.map(\.id)
    }

    func setting(_ row: Row, for id: TrackID) -> LifecycleState {
        var next = self
        next.set(row, for: id)
        return next
    }

    mutating func set(_ row: Row, for id: TrackID) {
        let track = Track(id: id, state: .row(row), attempt: attempt(of: id))
        switch places[id] {
        case nil:
            places[id] = tracks.count
            tracks.append(track)
        case .some(let place) where tracks[place].state.row != nil:
            tracks[place] = track
        case .some:
            self = LifecycleState(tracks: without([id]).tracks + [track])
        }
    }

    func without(_ ids: [TrackID]) -> LifecycleState {
        let removed = Set(ids)
        return LifecycleState(tracks: tracks.filter { !removed.contains($0.id) })
    }

    func leaving(_ ids: [TrackID]) -> LifecycleState {
        let past = ids.map { id in
            Track(
                id: id, state: .left(ended: self[id]?.hasAudio == true ? .ready : .failed),
                attempt: attempt(of: id))
        }
        return LifecycleState(tracks: without(ids).tracks + past)
    }
}
