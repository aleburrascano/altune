import AltuneShared
import AltuneStrings

public enum UnreleasedResultsContent: Equatable, Sendable {
    case nothing
    case loading(String)
    case failed(String)
    case empty(String)
    case preview([UnreleasedHit], hasMore: Bool)
    case rows([UnreleasedHit])

    package init(previewOf state: Load<[UnreleasedHit]>) {
        switch state {
        case .loaded(let hits) where hits.isEmpty:
            self = .nothing
        case .loaded(let hits):
            self = .preview(
                ResultsFilter.unreleasedPreview(of: hits),
                hasMore: ResultsFilter.hasMoreUnreleased(than: hits))
        case .loading:
            self = .looking
        case .failed:
            self = .unavailable
        }
    }

    package init(listOf state: Load<[UnreleasedHit]>) {
        switch state {
        case .loaded(let hits) where hits.isEmpty:
            self = .empty(Strings.Search.Unreleased.empty)
        case .loaded(let hits):
            self = .rows(hits)
        case .loading:
            self = .looking
        case .failed:
            self = .unavailable
        }
    }

    private static var looking: Self {
        .loading(Strings.Search.Unreleased.Looking.status)
    }

    private static var unavailable: Self {
        .failed(Strings.Search.Unreleased.Unavailable.failed)
    }
}
