import AltuneStrings

public enum MorePages: Equatable, Sendable {
    case idle
    case loading
    case failed(String)

    public var title: String {
        switch self {
        case .loading: Strings.Search.LoadMore.Loading.status
        case .failed: Strings.Search.LoadMore.Retry.action
        case .idle: Strings.Library.LoadMore.action
        }
    }
}
