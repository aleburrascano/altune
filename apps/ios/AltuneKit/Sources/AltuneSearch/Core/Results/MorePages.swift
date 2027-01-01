import AltuneShared

public enum MorePages: Equatable, Sendable {
    case idle
    case loading
    case failed(String)

    public var failure: String? {
        guard case .failed(let message) = self else { return nil }
        return message
    }

    private var isIdle: Bool {
        switch self {
        case .idle:
            return true
        case .loading, .failed:
            return false
        }
    }

    package func after(
        _ failure: RequestFailure,
        saying sentence: (_ reason: String) -> String
    ) -> MorePages {
        failure == .cancelled ? .idle : .failed(sentence(failure.reason))
    }

    package func after(reread hasMorePages: Bool) -> MorePages {
        guard case .failed = self, !hasMorePages else { return self }
        return .idle
    }

    public var canLoad: Bool {
        switch self {
        case .idle, .failed:
            return true
        case .loading:
            return false
        }
    }

    func canLoad(after page: LibraryTrackPage?) -> Bool {
        canLoad && page?.hasMore == true
    }

    package func asksNextPage(when row: TrackID, appearsIn page: LibraryTrackPage?) -> Bool {
        isIdle && page?.items.last?.id == row
    }
}

extension MorePages: ShowsLoading {
    package var showsLoading: Bool {
        self == .loading
    }
}
