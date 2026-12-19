import AltuneShared

extension RequestFailure {
    package var isCancelled: Bool {
        self == .cancelled
    }

    package var isReported: Bool {
        !isCancelled
    }
}
