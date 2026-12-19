import AltuneShared

package protocol SkippedRead {
    static var skipped: Self { get }
}

package enum ReadEnded: SkippedRead, Equatable, Sendable {
    case read
    case skipped
}

extension Optional: SkippedRead where Wrapped == RequestFailure {
    package static var skipped: RequestFailure? {
        .cancelled
    }
}

extension TopMatchOutcome: SkippedRead {
    package static var skipped: TopMatchOutcome {
        .cancelled
    }
}
