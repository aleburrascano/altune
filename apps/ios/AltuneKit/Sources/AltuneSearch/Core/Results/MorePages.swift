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

    public var canLoad: Bool {
        self != .loading
    }

    public var title: String {
        switch self {
        case .loading: Strings.Search.LoadMore.Loading.status
        case .failed: Strings.Search.LoadMore.Retry.action
        case .idle: Strings.Library.LoadMore.action
        }
    }
}
