import AltuneShared

public enum UnreleasedRail: Equatable, Sendable {
    case checking
    case unavailable
    case stillChecking
    case hidden
    case shown
}

extension Load where Value == UnreleasedList {
    package var rail: UnreleasedRail {
        switch self {
        case .loading:
            return .checking
        case .failed:
            return .unavailable
        case .loaded(let list) where !list.isServed:
            return .unavailable
        case .loaded(let list) where !list.items.isEmpty:
            return .shown
        case .loaded(let list):
            return list.isPending ? .stillChecking : .hidden
        }
    }
}
