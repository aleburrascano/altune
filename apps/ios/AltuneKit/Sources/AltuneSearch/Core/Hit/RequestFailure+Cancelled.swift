import AltuneShared

extension RequestFailure {
    package var isCancelled: Bool {
        self == .cancelled
    }
}
