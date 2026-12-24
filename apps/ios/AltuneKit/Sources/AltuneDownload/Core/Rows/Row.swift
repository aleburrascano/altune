package enum RowError: Equatable, Sendable {
    case download(ErrorReason)
    case replace
}

package struct Row: Equatable, Sendable {
    package enum Progress: Equatable, Sendable {
        case running(InFlightPhase, hasAudio: Bool)
        case completed
        case done
        case failed(RowError, refusal: RetryRefusal?)
        case retrying(RowError)
    }

    package let names: TrackNames
    package let progress: Progress

    package init(names: TrackNames, progress: Progress) {
        self.names = names
        self.progress = progress
    }

    package var phase: Phase {
        switch progress {
        case .running(let phase, _): phase.phase
        case .completed: .finishing
        case .done: .done
        case .failed: .failed
        case .retrying: .retrying
        }
    }

    package var hasAudio: Bool {
        switch progress {
        case .running(_, let hasAudio): hasAudio
        case .completed, .done: true
        case .failed(let error, _), .retrying(let error): error == .replace
        }
    }

    var isRunning: Bool {
        switch progress {
        case .running: true
        case .completed, .done, .failed, .retrying: false
        }
    }

    var isUnended: Bool {
        switch progress {
        case .running, .retrying: true
        case .completed, .done, .failed: false
        }
    }

    var isFinished: Bool {
        switch progress {
        case .completed, .done: true
        case .running, .failed, .retrying: false
        }
    }

    func moved(to progress: Progress) -> Row {
        Row(names: names, progress: progress)
    }
}
