import AltuneShared

extension SearchSignals {
    @MainActor
    func report(_ work: SearchWork, about: FailureSubject? = nil, _ failure: RequestFailure) {
        guard failure.isReported else { return }
        failed(work, about, failure)
    }
}
