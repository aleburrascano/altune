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

    private struct Song {
        let trackID: TrackID
        var asking: Asking
    }

    private var songs: [Song] = []
    private var loss = Loss.none

    package init() {}

    package var needsRound: Bool {
        loss != .none || songs.contains { $0.asking == .waitsForRound }
    }

    package mutating func eventsLost(in tracks: LifecycleState) -> Bool {
        guard loss == .none else {
            loss = .waitsForRound
            return false
        }
        takeLoss(in: tracks)
        return true
    }

    package mutating func roundCame(in tracks: LifecycleState) -> Bool {
        for index in songs.indices where songs[index].asking == .waitsForRound {
            songs[index].asking = .due
        }
        let isLostAgain = loss == .waitsForRound
        loss = .none
        if isLostAgain { takeLoss(in: tracks) }
        return isLostAgain
    }

    mutating func forgetLoss() {
        loss = .none
    }

    package mutating func next(in tracks: LifecycleState) -> TrackID? {
        songs.removeAll { $0.asking == .due && tracks.row($0.trackID)?.isUnended != true }
        let next = songs.firstIndex {
            $0.asking == .due && tracks.row($0.trackID)?.isRunning == true
        }
        guard let next else { return nil }
        songs[next].asking = .sent
        return songs[next].trackID
    }

    package mutating func songChanged(_ trackID: TrackID) {
        guard let index = index(of: trackID), songs[index].asking == .sent else { return }
        songs[index].asking = .outdated
    }

    package mutating func answered(_ trackID: TrackID) -> Bool {
        guard let index = index(of: trackID) else { return false }
        let asking = songs.remove(at: index).asking
        if asking != .sent { songs.append(Song(trackID: trackID, asking: .due)) }
        return asking == .sent
    }

    package mutating func errored(_ trackID: TrackID) {
        guard let index = index(of: trackID) else { return }
        songs.remove(at: index)
        songs.append(Song(trackID: trackID, asking: .waitsForRound))
    }

    private mutating func takeLoss(in tracks: LifecycleState) {
        loss = .taken
        for index in songs.indices {
            switch songs[index].asking {
            case .sent: songs[index].asking = .outdated
            case .waitsForRound: songs[index].asking = .due
            case .due, .outdated: break
            }
        }
        let new = tracks.ids { $0.row?.isUnended == true }.filter { index(of: $0) == nil }
        songs += new.map { Song(trackID: $0, asking: .due) }
    }

    private func index(of trackID: TrackID) -> Int? {
        songs.firstIndex { $0.trackID == trackID }
    }
}
