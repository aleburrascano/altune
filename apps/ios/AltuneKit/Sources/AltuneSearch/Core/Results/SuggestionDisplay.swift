import AltuneStrings

extension SuggestionKind {
    public var label: String {
        switch self {
        case .artist:
            return Strings.Search.Kind.Artist.title
        case .track:
            return Strings.Search.Kind.Track.title
        case .album:
            return Strings.Search.Kind.Album.title
        case .query, .other:
            return Strings.Search.Suggestion.Query.title
        }
    }
}
