import AltuneShared

public enum SearchView: Equatable, Sendable {
    case idle
    case loading
    case error(RequestFailure)
    case empty
    case results

    public init(query: String, pages: Load<[SearchPage]>) {
        guard SearchQuery.isSearchable(query) else {
            self = .idle
            return
        }
        switch pages {
        case .loading:
            self = .loading
        case .failed(let failure):
            self = .error(failure)
        case .loaded(let pages):
            self = pages.contains { !$0.results.isEmpty } ? .results : .empty
        }
    }
}

public struct Correction: Equatable, Sendable {
    public let corrected: String
    public let original: String

    public init?(page: SearchPage?) {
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
            return "Search failed"
        case .empty:
            return "No matches"
        case .results:
            let found = Format.count(count, noun: "result")
            return isPartial ? "\(found). Some results may be missing" : found
        }
    }
}

extension Sequence where Element == SearchPage {
    public var allResults: [Hit] {
        flatMap(\.results)
    }
}

extension Sequence where Element == Hit {
    public func ofKind(_ kind: HitKind) -> [Hit] {
        filter { $0.kind == kind }
    }
}
