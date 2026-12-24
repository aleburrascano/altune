package enum HeartWrite: Equatable, Sendable {
    case add
    case removeFromRow
    case removeFromList

    package var shownFirst: Bool? {
        switch self {
        case .add: true
        case .removeFromRow: false
        case .removeFromList: nil
        }
    }

    package func shown(after outcome: FavoriteAddOutcome?) -> Bool {
        switch self {
        case .add: outcome?.keepsEntry ?? true
        case .removeFromRow, .removeFromList: false
        }
    }

    package var shownOnFailure: Bool? {
        switch self {
        case .add: false
        case .removeFromRow: true
        case .removeFromList: nil
        }
    }
}
