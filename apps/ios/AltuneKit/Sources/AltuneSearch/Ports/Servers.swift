public struct SearchRequest: Equatable, Sendable {
    public let query: String
    public let offset: Int
    public let limit: Int
    public let searchID: String?
    public let kinds: [HitKind]

    public init(
        query: String,
        offset: Int = 0,
        limit: Int,
        searchID: String? = nil,
        kinds: [HitKind] = []
    ) {
        self.query = query
        self.offset = offset
        self.limit = limit
        self.searchID = searchID
        self.kinds = kinds
    }
}

public struct AlbumHint: Equatable, Sendable {
    public let title: String
    public let artist: String?

    public init(title: String, artist: String?) {
        self.title = title
        self.artist = artist
    }
}

public protocol SearchServer: Sendable {
    func search(_ request: SearchRequest) async throws(SearchFailure) -> SearchPage
    func suggest(_ query: String) async throws(SearchFailure) -> [Suggestion]
    func history() async throws(SearchFailure) -> [HistoryEntry]
    func record(query: String) async throws(SearchFailure)
    func clearHistory() async throws(SearchFailure)
    func unreleased(matching query: String) async throws(SearchFailure) -> [UnreleasedHit]
}

public protocol DetailServer: Sendable {
    func albumTracks(
        of source: HitSource,
        hint: AlbumHint
    ) async throws(SearchFailure) -> HitList
    func relatedTracks(of source: HitSource) async throws(SearchFailure) -> HitList
    func artistContent(of source: HitSource) async throws(SearchFailure) -> ArtistContent
    func artistUnreleased(
        of source: HitSource,
        artistName: String
    ) async throws(SearchFailure) -> UnreleasedList
    func libraryTracks(_ filter: LibraryFilter) async throws(SearchFailure) -> LibraryTrackPage
}

public protocol FavoritesServer: Sendable {
    func list() async throws(SearchFailure) -> [FavoriteEntry]
    func add(_ ref: FavoriteRef) async throws(SearchFailure)
    func remove(_ ref: FavoriteRef) async throws(SearchFailure)
}

public protocol LibraryServer: Sendable {
    func addTrack(_ track: NewTrack) async throws(SearchFailure) -> SavedTrack
    func retryDownload(trackID: String) async throws(SearchFailure)
}
