import AltuneShared

public struct HistoryEntry: Equatable, Sendable {
    public let query: String

    package init(query: String) {
        self.query = query
    }
}

extension Load where Value == [HistoryEntry] {
    package func clearable(isClearing: Bool) -> [HistoryEntry]? {
        guard !isClearing else { return nil }
        return value
    }
}

package struct HistoryClearing: Equatable, Sendable {
    private let before: [HistoryEntry]

    package init(before: [HistoryEntry]) {
        self.before = before
    }

    package var shownFirst: Load<[HistoryEntry]> {
        .loaded([])
    }

    package var shownOnFailure: Load<[HistoryEntry]> {
        .loaded(before)
    }
}

enum HistoryWrite: Hashable, Sendable {
    case record
    case clear
}
