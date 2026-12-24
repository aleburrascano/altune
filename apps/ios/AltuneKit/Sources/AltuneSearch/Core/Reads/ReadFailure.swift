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

extension Load {
    package var refreshable: Value? {
        value
    }

    package func reports(_ failure: RequestFailure) -> Bool {
        ReadFailure(failure, isShowingValue: value != nil) == .reported
    }

    package func after(_ failure: RequestFailure) -> Load<Value> {
        ReadFailure(failure, isShowingValue: value != nil) == .shown ? .failed(failure) : self
    }
}
