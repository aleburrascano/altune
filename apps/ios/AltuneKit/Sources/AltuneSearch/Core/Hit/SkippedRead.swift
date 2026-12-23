import AltuneShared

protocol SkippedRead {
    static var skipped: Self { get }
}

enum ReadTurn: Sendable {
    case reads
    case left
    case answered(any Sendable)

    func ended<Result: SkippedRead>() -> Result? {
        switch self {
        case .reads:
            return nil
        case .left:
            return Result.skipped
        case .answered(let answer):
            return (answer as? Result) ?? Result.skipped
        }
    }
}

package enum ReadEnded: SkippedRead, Equatable, Sendable {
    case read
    case skipped

    package func shown<State: ShowsLoading>(_ now: State, before: State) -> State {
        self == .skipped && now.showsLoading ? before : now
    }
}

package protocol ShowsLoading {
    var showsLoading: Bool { get }
}

extension Load: ShowsLoading {
    package var showsLoading: Bool {
        guard case .loading = self else { return false }
        return true
    }
}

extension ResolutionPhase: ShowsLoading {
    package var showsLoading: Bool {
        self == .loading
    }
}

extension MorePages: ShowsLoading {
    package var showsLoading: Bool {
        self == .loading
    }
}

extension Optional: SkippedRead where Wrapped == RequestFailure {
    static var skipped: RequestFailure? {
        .cancelled
    }
}

extension TopMatchOutcome: SkippedRead {
    static var skipped: TopMatchOutcome {
        .cancelled
    }
}
