import AltuneShared
import AltuneStrings

public enum LibraryTracksView: Equatable, Sendable {
    case loading(String)
    case failed(String)
    case empty(String)
    case rows(count: String, [LibraryRowValue], end: LibraryListEnd)

    package init(_ state: Load<LibraryTrackPage>, more: MorePages) {
        switch state {
        case .loading:
            self = .loading(Strings.Library.Loading.status)
        case .failed(let failure):
            self = .failed(Strings.Search.Load.failed(reason: failure.reason))
        case .loaded(let page) where page.items.isEmpty:
            self = .empty(Strings.Search.Library.empty)
        case .loaded(let page):
            self = .rows(
                count: Strings.Search.Library.count(count: page.total),
                page.items.map(LibraryRowValue.init), end: LibraryListEnd(more))
        }
    }
}
