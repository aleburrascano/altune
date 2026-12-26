public enum DiscoverPane: Equatable, Sendable {
    case suggestions
    case results
    case recent

    package init(suggestions: [Suggestion], hasResults: Bool) {
        self.init(hasSuggestions: !suggestions.isEmpty, hasResults: hasResults)
    }

    package init(hasResults: Bool) {
        self.init(hasSuggestions: false, hasResults: hasResults)
    }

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
