import AltuneShared

public struct SearchRequest: Equatable, Sendable {
    public let query: String
    public let offset: Int
    package let limit: Int
    public let searchID: String?
    package let kinds: [HitKind]

    package init(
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

    package init(title: String, artist: String?) {
        self.title = title
        self.artist = artist
    }
}

public protocol SearchServer: Sendable {
    func search(_ request: SearchRequest) async throws(RequestFailure) -> SearchPage
    func suggest(_ query: String) async throws(RequestFailure) -> [Suggestion]
    func history() async throws(RequestFailure) -> [HistoryEntry]
    func record(query: String) async throws(RequestFailure)
    func clearHistory() async throws(RequestFailure)
    func unreleased(matching query: String) async throws(RequestFailure) -> [UnreleasedHit]
}

public protocol DetailServer: Sendable {
    func albumTracks(
        of source: HitSource,
        hint: AlbumHint
    ) async throws(RequestFailure) -> HitList
    func relatedTracks(of source: HitSource) async throws(RequestFailure) -> HitList
    func artistContent(of source: HitSource) async throws(RequestFailure) -> ArtistContent
    func artistUnreleased(
        of source: HitSource,
        artistName: String,
        matching query: String
    ) async throws(RequestFailure) -> UnreleasedList
    func libraryTracks(_ filter: LibraryFilter) async throws(RequestFailure) -> LibraryTrackPage
    func releaseYear(of lookup: EnrichmentLookup) async throws(RequestFailure) -> Int?
    func guestArtists(of lookup: EnrichmentLookup) async throws(RequestFailure) -> [String]
    func reportWrongAlbum(_ report: WrongAlbumReport) async throws(RequestFailure)
}

public enum FavoriteAddOutcome: Equatable, Sendable {
    case added
    case full
}

public enum RetryOutcome: Equatable, Sendable {
    case started
    case notFailed
    case gone
}

public protocol FavoritesServer: Sendable {
    func list() async throws(RequestFailure) -> FavoriteList
    func add(_ ref: FavoriteRef) async throws(RequestFailure) -> FavoriteAddOutcome
    func remove(_ ref: FavoriteRef) async throws(RequestFailure)
}

public protocol LibraryServer: Sendable {
    func addTrack(_ track: NewTrack) async throws(RequestFailure) -> SavedTrack
    func retryDownload(trackID: String) async throws(RequestFailure) -> RetryOutcome
}
