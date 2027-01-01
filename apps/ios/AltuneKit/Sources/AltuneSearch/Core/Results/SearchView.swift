import AltuneShared
import AltuneStrings

public enum SearchView: Equatable, Sendable {
    case idle
    case loading
    case error(String)
    case empty
    case results

    package init(page: Load<SearchPage>) {
        switch page {
        case .loading:
            self = .loading
        case .failed(let failure):
            self = .error(Strings.Search.Results.Search.failed(reason: failure.reason))
        case .loaded(let page):
            self = page.results.isEmpty ? .empty : .results
        }
    }
}

extension SearchView {
    package func announcement(count: Int) -> String {
        switch self {
        case .idle, .loading, .error:
            return ""
        case .empty:
            return Strings.Search.Results.None.status
        case .results:
            return Strings.Search.Results.count(count: count)
        }
    }
}
