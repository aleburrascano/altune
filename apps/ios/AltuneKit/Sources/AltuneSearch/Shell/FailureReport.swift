import AltuneShared

extension SearchSignals {
    @MainActor
    func report(_ work: SearchWork, _ failure: RequestFailure) {
        guard failure != .cancelled else { return }
        failed(work, failure)
    }
}
