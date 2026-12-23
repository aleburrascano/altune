import AltuneStrings
import Foundation

package enum SearchQuery {
    static let minimumLength = 2
    static let searchDebounceSeconds: TimeInterval = 0.3
    static let suggestionDebounceSeconds: TimeInterval = 0.12
    static let maximumCodePoints = 200
    static let maximumWords = 32
    static let tooShortHint = Strings.Library.Search.Short.body(count: minimumLength)

    package static func isSearchable(_ text: String) -> Bool {
        text.trimmingCharacters(in: .whitespacesAndNewlines).count >= minimumLength
    }

    package static func hint(for typed: String) -> String? {
        typed.isEmpty || isSearchable(typed) ? nil : tooShortHint
    }

    package static func showsSuggestions(typed: String, committed: String) -> Bool {
        isSearchable(typed) && typed != committed
    }

    package static func announces(_ found: [Suggestion]) -> Bool {
        !found.isEmpty
    }

    package static func suggestions(
        _ fetched: [Suggestion], typed: String, committed: String
    ) -> [Suggestion] {
        showsSuggestions(typed: typed, committed: committed) ? fetched : []
    }

    package static func countsAsTyped(_ wanted: String) -> Bool {
        !wanted.isEmpty
    }

    package static func commits(typed: String, after committed: String) -> Bool {
        typed != committed && (typed.isEmpty || isSearchable(typed))
    }

    package static func committable(_ raw: String) -> String {
        let scalars = firstWords(of: raw).unicodeScalars.prefix(maximumCodePoints)
        return String(String.UnicodeScalarView(scalars))
            .split(whereSeparator: \.isWhitespace)
            .joined(separator: " ")
    }

    private static func firstWords(of text: String) -> String {
        var words = 0
        var insideWord = false
        var end = text.startIndex
        for index in text.indices {
            if text[index].isWhitespace {
                insideWord = false
                continue
            }
            if !insideWord {
                if words == maximumWords { return String(text[..<end]) }
                words += 1
                insideWord = true
            }
            end = text.index(after: index)
        }
        return text
    }
}
