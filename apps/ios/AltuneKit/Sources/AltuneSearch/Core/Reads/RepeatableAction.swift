package enum RepeatableAction: Equatable, Sendable {
    case idle
    case running(lastFailure: String?)
    case failed(String)

    package init(isRunning: Bool, failure: String?) {
        guard !isRunning else {
            self = .running(lastFailure: failure)
            return
        }
        self = failure.map(Self.failed) ?? .idle
    }

    package var isRunning: Bool {
        guard case .running = self else { return false }
        return true
    }

    package var failure: String? {
        switch self {
        case .idle:
            return nil
        case .running(let lastFailure):
            return lastFailure
        case .failed(let failure):
            return failure
        }
    }

    package var started: RepeatableAction {
        RepeatableAction(isRunning: true, failure: failure)
    }

    package var ended: RepeatableAction {
        RepeatableAction(isRunning: false, failure: failure)
    }

    package func showing(_ failure: String?) -> RepeatableAction {
        RepeatableAction(isRunning: isRunning, failure: failure)
    }
}
