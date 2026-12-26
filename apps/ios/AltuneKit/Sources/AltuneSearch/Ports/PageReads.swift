import AltuneShared

extension SearchServer {
    func page(of target: DetailTarget) async throws(RequestFailure) -> FoundPage? {
        guard let request = target.lookupRequest else { return nil }
        return target.found(in: try await search(request)).map { FoundPage(hit: $0) }
    }
}

extension DetailServer {
    func albumPage(of target: DetailTarget) async throws(RequestFailure) -> FoundPage? {
        try await albumPage(of: target.source).map(FoundPage.init)
    }
}
