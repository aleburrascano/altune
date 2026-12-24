package struct OwedAnswers {
    private enum Asking {
        case due
        case sent
        case outdated
        case waitsForRound
    }

    private enum Loss {
        case none
        case taken
        case waitsForRound
    }

    private struct OwedTrack {
        let id: TrackID
        var asking: Asking
    }

    private var tracks: [OwedTrack] = []
    private var loss = Loss.none

    package init() {}

    package var needsRound: Bool {
        loss != .none || tracks.contains { $0.asking == .waitsForRound }
    }

    package mutating func eventsLost(in state: LifecycleState) -> Bool {
        guard loss == .none else {
            loss = .waitsForRound
            return false
        }
        takeLoss(in: state)
        return true
    }

    package mutating func roundCame(in state: LifecycleState) -> Bool {
        for index in tracks.indices where tracks[index].asking == .waitsForRound {
            tracks[index].asking = .due
        }
        let isLostAgain = loss == .waitsForRound
        loss = .none
        if isLostAgain { takeLoss(in: state) }
        return isLostAgain
    }

    mutating func forgetLoss() {
        loss = .none
    }

    package mutating func next(in state: LifecycleState) -> TrackID? {
        tracks.removeAll { $0.asking == .due && state.row($0.id)?.isUnended != true }
        let next = tracks.firstIndex {
            $0.asking == .due && state.row($0.id)?.isRunning == true
        }
        guard let next else { return nil }
        tracks[next].asking = .sent
        return tracks[next].id
    }

    package mutating func trackChanged(_ id: TrackID) {
        guard let index = index(of: id), tracks[index].asking == .sent else { return }
        tracks[index].asking = .outdated
    }

    package mutating func answered(_ id: TrackID) -> Bool {
        guard let index = index(of: id) else { return false }
        let asking = tracks.remove(at: index).asking
        if asking != .sent { tracks.append(OwedTrack(id: id, asking: .due)) }
        return asking == .sent
    }

    package mutating func unsettled(_ id: TrackID) {
        guard let index = index(of: id) else { return }
        tracks.remove(at: index)
        tracks.append(OwedTrack(id: id, asking: .waitsForRound))
    }

    private mutating func takeLoss(in state: LifecycleState) {
        loss = .taken
        for index in tracks.indices {
            switch tracks[index].asking {
            case .sent: tracks[index].asking = .outdated
            case .waitsForRound: tracks[index].asking = .due
            case .due, .outdated: break
            }
        }
        let known = Set(tracks.map(\.id))
        let new = state.ids { $0.row?.isUnended == true }.filter { !known.contains($0) }
        tracks += new.map { OwedTrack(id: $0, asking: .due) }
    }

    private func index(of id: TrackID) -> Int? {
        tracks.firstIndex { $0.id == id }
    }
}
