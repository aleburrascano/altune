import AltuneShared

package protocol SkippedRead {
    static var skipped: Self { get }
}

package struct ReadEnded: SkippedRead, Sendable {
    package static let skipped = ReadEnded()

    package init() {}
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
