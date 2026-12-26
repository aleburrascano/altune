import AltuneShared

package protocol SearchServer: Sendable {
    func search(_ request: SearchRequest) async throws(RequestFailure) -> SearchPage
    func suggest(_ query: Query) async throws(RequestFailure) -> [Suggestion]
    func history() async throws(RequestFailure) -> [HistoryEntry]
    func record(query: Query, _ writing: Writing) async throws(RequestFailure)
    func clearHistory(_ writing: Writing) async throws(RequestFailure)
    func unreleased(matching query: Query) async throws(RequestFailure) -> [UnreleasedHit]
}

package protocol DetailServer: Sendable {
    func albumPage(of source: HitSource) async throws(RequestFailure) -> AlbumPage?
    func artistPage(of source: HitSource) async throws(RequestFailure) -> ArtistPage
    func artistUnreleased(
        of source: HitSource,
        artistName: String,
        matching query: String
    ) async throws(RequestFailure) -> UnreleasedList
    func artistUnreleased(
        of source: HitSource,
        limit: Int?,
        matching query: String
    ) async throws(RequestFailure) -> UnreleasedList
    func libraryTracks(
        _ filter: LibraryFilter,
        _ page: LibraryPageRequest
    ) async throws(RequestFailure) -> LibraryTrackPage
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
}

public struct CatalogServers: Sendable {
    package let search: any SearchServer
    package let detail: any DetailServer

    package init(search: any SearchServer, detail: any DetailServer) {
        self.search = search
        self.detail = detail
    }
}

public struct CollectionServers: Sendable {
    package let favorites: any FavoritesServer
    package let library: any LibraryServer

    package init(favorites: any FavoritesServer, library: any LibraryServer) {
        self.favorites = favorites
        self.library = library
    }
}

public struct SearchServers: Sendable {
    package let catalog: CatalogServers
    package let collection: CollectionServers

    package init(catalog: CatalogServers, collection: CollectionServers) {
        self.catalog = catalog
        self.collection = collection
    }
}
