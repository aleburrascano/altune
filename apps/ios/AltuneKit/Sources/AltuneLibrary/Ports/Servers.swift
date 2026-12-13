import AltuneShared

public protocol LibraryContentServer: Sendable {
    func tracks(
        in scope: TrackScope,
        _ request: PageRequest
    ) async throws(RequestFailure) -> TrackPage
    func albums(_ request: PageRequest) async throws(RequestFailure) -> GroupPage<AlbumGroup>
    func artists(_ request: PageRequest) async throws(RequestFailure) -> GroupPage<ArtistGroup>
    func featuring(_ artist: FeaturedArtist) async throws(RequestFailure) -> FeaturingList
    func facts(trackID: String) async throws(RequestFailure) -> TrackFacts?
    func deleteTrack(id: String) async throws(RequestFailure)
    func retryDownload(trackID: String) async throws(RequestFailure)
    func reacquire(trackID: String) async throws(RequestFailure)
    func setTrackNumber(id: String, to number: Int) async throws(RequestFailure)
}

public protocol PlaylistsServer: Sendable {
    func list(_ request: PlaylistListRequest) async throws(RequestFailure) -> GroupPage<Playlist>
    func detail(id: String) async throws(RequestFailure) -> PlaylistDetail
    func create(name: String, idempotencyKey: String) async throws(RequestFailure) -> Playlist
    func rename(id: String, to name: String) async throws(RequestFailure) -> Playlist
    func delete(id: String) async throws(RequestFailure)
    func addTracks(
        _ trackIDs: [String],
        to playlistID: String
    ) async throws(RequestFailure) -> AddOutcome
    func removeTracks(
        _ trackIDs: [String],
        from playlistID: String
    ) async throws(RequestFailure) -> Int
    func reorder(_ trackIDs: [String], in playlistID: String) async throws(RequestFailure)
}

public protocol MaintenanceServer: Sendable {
    func backfillFeatured(offset: Int) async throws(RequestFailure) -> BackfillPage
    func clearSearchHistory() async throws(RequestFailure)
}
