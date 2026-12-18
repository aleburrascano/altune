import AltuneStrings
import Foundation

public enum SearchQuery {
    package static let minimumLength = 2
    package static let maximumCodePoints = 200
    package static let maximumWords = 32
    package static let tooShortHint = Strings.Library.Search.Short.body(count: minimumLength)

    public static func isSearchable(_ text: String) -> Bool {
        text.trimmingCharacters(in: .whitespacesAndNewlines).count >= minimumLength
    }

    public static func committable(_ raw: String) -> String {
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
