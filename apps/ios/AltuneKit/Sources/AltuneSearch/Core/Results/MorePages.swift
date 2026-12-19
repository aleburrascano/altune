import AltuneShared
import AltuneStrings

public enum MorePages: Equatable, Sendable {
    case idle
    case loading
    case failed(String)

    public var failure: String? {
        guard case .failed(let message) = self else { return nil }
        return message
    }

    package func showsButton(hasMorePages: Bool) -> Bool {
        hasMorePages || self != .idle
    }

    package func after(_ failure: RequestFailure) -> MorePages {
        failure == .cancelled
            ? .idle : .failed(Strings.Search.LoadMore.failed(reason: failure.reason))
    }

    package func after(_ ended: ReadEnded, before: MorePages) -> MorePages {
        ended == .skipped ? before : self
    }

    public var canLoad: Bool {
        self != .loading
    }

    package func canLoad(after pages: [SearchPage]) -> Bool {
        canLoad && NextPage.after(pages) != nil
    }

    public var title: String {
        switch self {
        case .loading: Strings.Search.LoadMore.Loading.status
        case .failed: Strings.Search.LoadMore.Retry.action
        case .idle: Strings.Library.LoadMore.action
        }
    }
}
