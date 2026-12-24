package enum TrackNews: Equatable, Sendable {
    case started(TrackNames)
    case progressed(InFlightPhase, TrackNames)
    case completed
    case failed(ErrorReason)
    case replaceFailed
    case deleted

    package var changesLibrary: Bool {
        switch self {
        case .progressed: false
        case .started, .completed, .failed, .replaceFailed, .deleted: true
        }
    }

    var endsRun: Bool {
        switch self {
        case .started, .progressed: false
        case .completed, .failed, .replaceFailed, .deleted: true
        }
    }
}

package enum RetryStep: Equatable, Sendable {
    case sent
    case accepted
    case refused(RetryRefusal)
}

package enum LifecycleEvent: Equatable, Sendable {
    case news(TrackID, TrackNews, attempt: Attempt? = nil)
    case listed([ListedTrack], failedWhenAsked: Set<TrackID>)
    case retry(TrackID, RetryStep)
    case timeUp(TrackID)
    case dismissed(TrackID)
    case failedCleared
    case signedOut
}

package enum TimerCommand: Equatable, Sendable {
    case start(TrackID, milliseconds: Int)
    case stop(TrackID)
    case stopAll
}

package struct LifecycleStep: Equatable, Sendable {
    package let state: LifecycleState
    package let commands: [TimerCommand]
}

package enum Lifecycle {
    private static let finishingDwellMilliseconds = 500
    private static let doneHoldMilliseconds = 1_200
    private static let finishedLimit = 256
    private static let failedLimit = 256

    package static func next(_ state: LifecycleState, _ event: LifecycleEvent) -> LifecycleStep? {
        switch event {
        case .news(let id, let news, let attempt): heard(news, about: id, of: attempt, in: state)
        case .listed(let tracks, let failedWhenAsked):
            listed(tracks, failedWhenAsked, in: state)
        case .retry(let id, let step): retried(step, id, in: state)
        case .timeUp(let id): timeUp(id, in: state)
        case .dismissed(let id):
            state.row(id)?.phase.isFailed == true ? left([id], in: state) : nil
        case .failedCleared: failedCleared(in: state)
        case .signedOut: LifecycleStep(state: .empty, commands: [.stopAll])
        }
    }

    private static func heard(
        _ news: TrackNews, about id: TrackID, of attempt: Attempt?, in state: LifecycleState
    ) -> LifecycleStep? {
        guard let attempt else { return heard(news, about: id, in: state) }
        let isRunning = state.row(id)?.isRunning == true
        let known = state.attempt(of: id)
        if let known, attempt < known || (attempt == known && !isRunning) { return nil }
        let isNewer = known.map { $0 < attempt } ?? false
        let newer = isNewer ? takenOver(id, by: attempt, in: state) : nil
        guard let next = heard(news, about: id, in: newer?.state ?? state) else { return newer }
        return LifecycleStep(
            state: next.state.noting(attempt, of: id),
            commands: (newer?.commands ?? []) + next.commands)
    }

    private static func takenOver(
        _ id: TrackID, by attempt: Attempt, in state: LifecycleState
    ) -> LifecycleStep {
        if state.row(id)?.isRunning == true {
            return LifecycleStep(state: state.noting(attempt, of: id), commands: [])
        }
        let row = Row(
            names: state.row(id)?.names ?? .unknown,
            progress: .running(.finding, hasAudio: false))
        return LifecycleStep(
            state: state.setting(row, for: id).noting(attempt, of: id), commands: [.stop(id)])
    }

    private static func heard(
        _ news: TrackNews, about id: TrackID, in state: LifecycleState
    ) -> LifecycleStep? {
        switch news {
        case .started(let names): started(id, names, in: state)
        case .progressed(let phase, let names): progressed(id, to: (phase, names), in: state)
        case .completed: completed(id, in: state)
        case .failed(let reason): failed(id, reason, in: state)
        case .replaceFailed: listedAsFailed(id, .failed(.replace, refusal: nil), in: state)
        case .deleted: LifecycleStep(state: state.without([id]), commands: [.stop(id)])
        }
    }

    private static func listed(
        _ tracks: [ListedTrack], _ failedWhenAsked: Set<TrackID>, in state: LifecycleState
    ) -> LifecycleStep? {
        var next = state
        for track in tracks {
            let isKnownFailure = failedWhenAsked.contains(track.id)
            let row = track.row(over: next[track.id], failedWhenAsked: isKnownFailure)
            if let row { next.set(row, for: track.id) }
        }
        return next == state ? nil : LifecycleStep(state: next, commands: [])
    }

    private static func started(
        _ id: TrackID, _ names: TrackNames, in state: LifecycleState
    ) -> LifecycleStep? {
        let row = state.row(id)
        let isStale = state[id]?.hasAudio == true || isBehind(row, .finding)
        if isStale && row?.phase.isFailed != true { return nil }
        let next = Row(
            names: names.filled(from: row?.names), progress: .running(.finding, hasAudio: false))
        return LifecycleStep(state: state.setting(next, for: id), commands: [.stop(id)])
    }

    private static func progressed(
        _ id: TrackID, to step: (phase: InFlightPhase, names: TrackNames), in state: LifecycleState
    ) -> LifecycleStep? {
        let row = state.row(id)
        guard !isBehind(row, step.phase) else { return nil }
        let hasAudio = state[id]?.hasAudio == true
        let next = Row(
            names: step.names.filled(from: row?.names),
            progress: row?.progress == .completed
                ? .completed : .running(step.phase, hasAudio: hasAudio))
        return LifecycleStep(state: state.setting(next, for: id), commands: [])
    }

    private static func completed(_ id: TrackID, in state: LifecycleState) -> LifecycleStep? {
        let track = state[id]
        guard track != .left(ended: .ready), track?.row?.progress != .done else { return nil }
        let row = Row(names: track?.row?.names ?? .unknown, progress: .completed)
        let next = LifecycleStep(
            state: state.setting(row, for: id),
            commands: [.stop(id), .start(id, milliseconds: finishingDwellMilliseconds)])
        return forgettingOldest(next, keeping: [id])
    }

    private static func failed(
        _ id: TrackID, _ reason: ErrorReason, in state: LifecycleState
    ) -> LifecycleStep? {
        guard state[id] != .left(ended: .failed) else { return nil }
        return listedAsFailed(id, .failed(.download(reason), refusal: nil), in: state)
    }

    private static func retried(
        _ step: RetryStep, _ id: TrackID, in state: LifecycleState
    ) -> LifecycleStep? {
        guard let row = state.row(id) else { return nil }
        switch (step, row.progress) {
        case (.sent, .failed(let error, _)):
            return moved(id, to: row.moved(to: .retrying(error)), in: state)
        case (.accepted, .retrying):
            let running = row.moved(to: .running(.finding, hasAudio: false))
            return moved(id, to: running, in: state.noting(state.attempt(of: id)?.next, of: id))
        case (.refused(let refusal), .retrying(let error)):
            return listedAsFailed(id, .failed(error, refusal: refusal), in: state)
        case (.sent, _), (.accepted, _), (.refused, _):
            return nil
        }
    }

    private static func moved(
        _ id: TrackID, to row: Row, in state: LifecycleState
    ) -> LifecycleStep {
        LifecycleStep(state: state.setting(row, for: id), commands: [.stop(id)])
    }

    private static func timeUp(_ id: TrackID, in state: LifecycleState) -> LifecycleStep? {
        guard let row = state.row(id) else { return nil }
        switch row.progress {
        case .completed:
            return LifecycleStep(
                state: state.setting(row.moved(to: .done), for: id),
                commands: [.start(id, milliseconds: doneHoldMilliseconds)])
        case .done:
            return left([id], in: state)
        case .running, .failed, .retrying:
            return nil
        }
    }

    private static func failedCleared(in state: LifecycleState) -> LifecycleStep? {
        let ids = state.failedIDs
        return ids.isEmpty ? nil : left(ids, in: state)
    }

    private static func listedAsFailed(
        _ id: TrackID, _ progress: Row.Progress, in state: LifecycleState
    ) -> LifecycleStep {
        let row = Row(names: state.row(id)?.names ?? .unknown, progress: progress)
        let listed = state.setting(row, for: id)
        let others = listed.failedIDs.filter { $0 != id }
        let next = left(oldest(of: others, over: failedLimit - 1), in: listed)
        return LifecycleStep(state: next.state, commands: [.stop(id)] + next.commands)
    }

    private static func left(_ ids: [TrackID], in state: LifecycleState) -> LifecycleStep {
        let next = LifecycleStep(
            state: state.leaving(ids), commands: ids.map { .stop($0) })
        return forgettingOldest(next, keeping: ids)
    }

    private static func forgettingOldest(
        _ step: LifecycleStep, keeping kept: [TrackID]
    ) -> LifecycleStep {
        let past = step.state.ids { $0.row == nil }
        let finished = step.state.ids { $0.row?.isFinished == true }
        let others = (past + finished).filter { !kept.contains($0) }
        let forgotten = oldest(of: others, over: finishedLimit - kept.count)
        guard !forgotten.isEmpty else { return step }
        return LifecycleStep(
            state: step.state.without(forgotten),
            commands: step.commands + forgotten.map { .stop($0) })
    }

    private static func oldest(of ids: [TrackID], over limit: Int) -> [TrackID] {
        Array(ids.prefix(max(ids.count - limit, 0)))
    }

    private static func isBehind(_ row: Row?, _ next: InFlightPhase) -> Bool {
        guard let row, row.phase != .retrying else { return false }
        return next.phase.rank < row.phase.rank
    }
}
