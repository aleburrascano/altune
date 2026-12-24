import AltuneShared
import AltuneStrings

public enum RecentList: Equatable, Sendable {
    case loading(String)
    case failed(String)
    case start
    case entries([HistoryEntry])

    package init(_ state: Load<[HistoryEntry]>) {
        switch state {
        case .loading:
            self = .loading(Strings.Search.Recent.Loading.status)
        case .failed(let failure):
            self = .failed(Strings.Search.Recent.Load.failed(reason: failure.reason))
        case .loaded(let entries) where entries.isEmpty:
            self = .start
        case .loaded(let entries):
            self = .entries(entries)
        }
    }
}
