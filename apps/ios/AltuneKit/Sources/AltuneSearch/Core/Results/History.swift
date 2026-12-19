import AltuneShared

public enum SuggestionKind: Equatable, Sendable {
    case artist
    case track
    case album
    case query
    case other
}

public struct Suggestion: Equatable, Sendable {
    public let text: String
    public let kind: SuggestionKind

    package init(text: String, kind: SuggestionKind) {
        self.text = text
        self.kind = kind
    }
}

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

package enum HistoryWrite: Hashable, Sendable {
    case record
    case clear
}
