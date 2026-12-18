import AltuneShared

extension SearchSignals {
    @MainActor
    func report(_ work: SearchWork, about: String? = nil, _ failure: RequestFailure) {
        guard failure != .cancelled else { return }
        failed(work, about, failure)
    }
}
