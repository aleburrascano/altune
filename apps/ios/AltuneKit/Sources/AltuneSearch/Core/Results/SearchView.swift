import AltuneShared
import AltuneStrings

public enum SearchView: Equatable, Sendable {
    case idle
    case loading
    case error(String)
    case empty
    case results

    package init(query: String, pages: Load<[SearchPage]>) {
        guard SearchQuery.isSearchable(query) else {
            self = .idle
            return
        }
        switch pages {
        case .loading:
            self = .loading
        case .failed(let failure):
            self = .error(Strings.Search.Results.Search.failed(reason: failure.reason))
        case .loaded(let pages):
            self = pages.contains { !$0.results.isEmpty } ? .results : .empty
        }
    }
}

public struct Correction: Equatable, Sendable {
    public let corrected: String
    public let original: String

    package init?(page: SearchPage?) {
        guard let corrected = page?.correctedQuery, !corrected.isEmpty,
            let original = page?.originalQuery, !original.isEmpty
        else { return nil }
        self.corrected = corrected
        self.original = original
    }
}

extension SearchView {
    public func announcement(count: Int, isPartial: Bool) -> String {
        switch self {
        case .idle, .loading:
            return ""
        case .error:
            return Strings.Search.Results.Announcement.failed
        case .empty:
            return Strings.Search.Results.None.status
        case .results:
            return isPartial
                ? Strings.Search.Results.Partial.count(count: count)
                : Strings.Search.Results.count(count: count)
        }
    }
}

extension Sequence where Element == SearchPage {
    package var allResults: [Hit] {
        flatMap(\.results)
    }
}

extension Sequence where Element == Hit {
    package func ofKind(_ kind: HitKind) -> [Hit] {
        filter { $0.kind == kind }
    }
}
