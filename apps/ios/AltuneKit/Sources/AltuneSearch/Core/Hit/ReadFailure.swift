import AltuneShared

package enum ReadFailure: Equatable, Sendable {
    case cancelled
    case reported
    case shown

    package init(_ failure: RequestFailure, isShowingValue: Bool) {
        if failure == .cancelled {
            self = .cancelled
        } else {
            self = isShowingValue ? .reported : .shown
        }
    }
}
