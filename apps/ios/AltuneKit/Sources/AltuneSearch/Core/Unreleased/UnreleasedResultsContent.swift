import AltuneShared
import AltuneStrings

public enum UnreleasedResultsContent: Equatable, Sendable {
    case nothing
    case loading(String)
    case failed(String)
    case empty(String)
    case preview([UnreleasedHit], hasMore: Bool)
    case rows([UnreleasedHit])

    package init(_ state: Load<[UnreleasedHit]>, isPreview: Bool) {
        switch state {
        case .loading:
            self = .loading(Strings.Search.Unreleased.Looking.status)
        case .failed:
            self = .failed(Strings.Search.Unreleased.Unavailable.failed)
        case .loaded(let hits) where hits.isEmpty:
            self = isPreview ? .nothing : .empty(Strings.Search.Unreleased.empty)
        case .loaded(let hits) where isPreview:
            self = .preview(
                ResultsFilter.unreleasedPreview(of: hits),
                hasMore: ResultsFilter.hasMoreUnreleased(than: hits))
        case .loaded(let hits):
            self = .rows(hits)
        }
    }
}
