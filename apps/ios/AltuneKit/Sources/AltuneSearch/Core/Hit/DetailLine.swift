import AltuneStrings

enum DetailLine {
    static func joining(_ parts: [String]) -> String {
        parts.dropFirst().reduce(parts.first ?? "") {
            Strings.Search.Line.Next.title(line: $0, next: $1)
        }
    }
}
