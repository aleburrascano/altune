import AltuneStrings

package enum DetailLine {
    package static func joining(_ parts: [String]) -> String {
        parts.dropFirst().reduce(parts.first ?? "") {
            Strings.Search.Line.Next.title(line: $0, next: $1)
        }
    }
}
