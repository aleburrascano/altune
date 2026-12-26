public enum DiscoverPane: Equatable, Sendable {
    case results
    case recent

    package init(hasResults: Bool) {
        self = hasResults ? .results : .recent
    }
}
