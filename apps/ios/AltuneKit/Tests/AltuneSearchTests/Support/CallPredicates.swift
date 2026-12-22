import AltuneSearchTesting

extension FakeSearchServer.Call {
    var isSearch: Bool {
        if case .search = self { return true }
        return false
    }

    var searched: String? {
        guard case .search(let request) = self else { return nil }
        return request.query
    }

    var isSuggest: Bool {
        if case .suggest = self { return true }
        return false
    }

    var isHistory: Bool { self == .history }
}
