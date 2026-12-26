import AltuneShared
import AltuneStrings

public enum SearchView: Equatable, Sendable {
    case idle
    case loading
    case error(String)
    case empty
    case results

    package init(pages: Load<[SearchPage]>) {
        switch pages {
        case .loading:
            self = .loading
        case .failed(let failure):
            self = .error(Strings.Search.Results.Search.failed(reason: failure.reason))
        case .loaded(let pages):
            self = pages.contains { !$0.results.isEmpty } ? .results : .empty
        }
    }

    package init(page: Load<SearchPage>) {
        self.init(pages: .loading)
    }
}

extension SearchView {
    package func announcement(count: Int) -> String {
        ""
    }

    package func announcement(count: Int, isPartial: Bool) -> String {
        switch self {
        case .idle, .loading, .error:
            return ""
        case .empty:
            return Strings.Search.Results.None.status
        case .results:
            return isPartial
                ? Strings.Search.Results.Partial.count(count: count)
                : Strings.Search.Results.count(count: count)
        }
    }
}
