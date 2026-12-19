public enum DiscoverPane: Equatable, Sendable {
    case suggestions
    case results
    case recent

    package init(hasSuggestions: Bool, hasResults: Bool) {
        if hasSuggestions {
            self = .suggestions
        } else if hasResults {
            self = .results
        } else {
            self = .recent
        }
    }
}
