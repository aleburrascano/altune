import AltuneStrings

package enum RetryOutcome: Equatable, Sendable {
    case started
    case notFailed
    case gone

    package var message: String? {
        switch self {
        case .started:
            return nil
        case .notFailed:
            return Strings.Download.Retry.NotFailed.failed
        case .gone:
            return Strings.Download.Retry.Gone.failed
        }
    }
}
