import AltuneStrings

public enum LibraryListEnd: Equatable, Sendable {
    case nothing
    case loading(String)
    case retry(String)

    package init(_ more: MorePages) {
        switch more {
        case .idle: self = .nothing
        case .loading: self = .loading(Strings.Library.Loading.status)
        case .failed(let message): self = .retry(message)
        }
    }
}
