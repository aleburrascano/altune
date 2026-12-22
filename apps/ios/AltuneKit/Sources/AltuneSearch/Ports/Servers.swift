import AltuneShared

package struct AlbumHint: Equatable, Sendable {
    package let title: String
    package let artist: String?

    package init(title: String, artist: String?) {
        self.title = title
        self.artist = artist
    }
}

package enum FavoriteAddOutcome: Equatable, Sendable {
    case added
    case full
}

package protocol SearchServer: Sendable {
    func search(_ request: SearchRequest) async throws(RequestFailure) -> SearchPage
    func suggest(_ query: String) async throws(RequestFailure) -> [Suggestion]
    func history() async throws(RequestFailure) -> [HistoryEntry]
    func record(query: String, _ writing: Writing) async throws(RequestFailure)
    func clearHistory(_ writing: Writing) async throws(RequestFailure)
    func unreleased(matching query: String) async throws(RequestFailure) -> [UnreleasedHit]
}

package protocol DetailServer: Sendable {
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
    func libraryTracks(
        _ filter: LibraryFilter,
        _ page: LibraryPageRequest
    ) async throws(RequestFailure) -> LibraryTrackPage
    func releaseYear(of lookup: EnrichmentLookup) async throws(RequestFailure) -> Int?
    func guestArtists(of lookup: EnrichmentLookup) async throws(RequestFailure) -> [String]
    func reportWrongAlbum(_ report: WrongAlbumReport, _ writing: Writing)
        async throws(RequestFailure)
}

package protocol FavoritesServer: Sendable {
    func list() async throws(RequestFailure) -> FavoriteList
    func add(_ ref: FavoriteRef, _ writing: Writing) async throws(RequestFailure)
        -> FavoriteAddOutcome
    func remove(_ ref: FavoriteRef, _ writing: Writing) async throws(RequestFailure)
}

package protocol LibraryServer: Sendable {
    func addTrack(_ track: NewTrack, _ writing: Writing) async throws(RequestFailure) -> SavedTrack
    func retryDownload(trackID: TrackID, _ writing: Writing) async throws(RequestFailure)
        -> RetryOutcome
}
