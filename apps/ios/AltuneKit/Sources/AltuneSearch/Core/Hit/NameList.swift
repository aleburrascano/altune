import AltuneStrings

package enum NameList {
    package static func joining(_ names: [String]) -> String {
        names.dropFirst().reduce(names.first ?? "") {
            Strings.Search.Names.Next.title(names: $0, next: $1)
        }
    }
}
