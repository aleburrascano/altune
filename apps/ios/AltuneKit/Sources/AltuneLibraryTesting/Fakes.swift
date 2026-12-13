import AltuneLibrary
import AltuneShared
import AltuneTestSupport
import Foundation

public typealias Answer<Input: Sendable, Output: Sendable> =
    @Sendable (Input) async -> Result<Output, RequestFailure>
public typealias Answer2<First: Sendable, Second: Sendable, Output: Sendable> =
    @Sendable (First, Second) async -> Result<Output, RequestFailure>

public actor FakeLibraryContentServer: LibraryContentServer {
    public enum Call: Equatable, Sendable {
        case tracks(TrackScope, PageRequest)
        case albums(PageRequest)
        case artists(PageRequest)
        case featuring(FeaturedArtist)
        case facts(String)
        case delete(String)
        case retry(String)
        case reacquire(String)
        case trackNumber(String, Int)
    }

    public let log = CallLog<Call>()

    private var tracksReply: Answer2<TrackScope, PageRequest, TrackPage> = { _, _ in
        .failure(.offline)
    }
    private var albumsReply: Answer<PageRequest, GroupPage<AlbumGroup>> = { _ in
        .failure(.offline)
    }
    private var artistsReply: Answer<PageRequest, GroupPage<ArtistGroup>> = { _ in
        .failure(.offline)
    }
    private var featuringReply: Answer<FeaturedArtist, FeaturingList> = { _ in
        .failure(.offline)
    }
    private var factsReply: Answer<String, TrackFacts?> = { _ in .success(nil) }
    private var deleteReply: Answer<String, Void> = { _ in .success(()) }
    private var retryReply: Answer<String, Void> = { _ in .success(()) }
    private var reacquireReply: Answer<String, Void> = { _ in .success(()) }
    private var trackNumberReply: Answer2<String, Int, Void> = { _, _ in .success(()) }

    public init() {}

    public func onFacts(_ reply: @escaping Answer<String, TrackFacts?>) {
        factsReply = reply
    }

    public func onReacquire(_ reply: @escaping Answer<String, Void>) {
        reacquireReply = reply
    }

    public func onTrackNumber(_ reply: @escaping Answer2<String, Int, Void>) {
        trackNumberReply = reply
    }

    public func onTracks(_ reply: @escaping Answer2<TrackScope, PageRequest, TrackPage>) {
        tracksReply = reply
    }

    public func onAlbums(_ reply: @escaping Answer<PageRequest, GroupPage<AlbumGroup>>) {
        albumsReply = reply
    }

    public func onArtists(_ reply: @escaping Answer<PageRequest, GroupPage<ArtistGroup>>) {
        artistsReply = reply
    }

    public func onFeaturing(_ reply: @escaping Answer<FeaturedArtist, FeaturingList>) {
        featuringReply = reply
    }

    public func onDelete(_ reply: @escaping Answer<String, Void>) {
        deleteReply = reply
    }

    public func onRetry(_ reply: @escaping Answer<String, Void>) {
        retryReply = reply
    }

    public func tracks(
        in scope: TrackScope,
        _ request: PageRequest
    ) async throws(RequestFailure) -> TrackPage {
        await log.record(.tracks(scope, request))
        return try await tracksReply(scope, request).get()
    }

    public func albums(
        _ request: PageRequest
    ) async throws(RequestFailure) -> GroupPage<AlbumGroup> {
        await log.record(.albums(request))
        return try await albumsReply(request).get()
    }

    public func artists(
        _ request: PageRequest
    ) async throws(RequestFailure) -> GroupPage<ArtistGroup> {
        await log.record(.artists(request))
        return try await artistsReply(request).get()
    }

    public func featuring(_ artist: FeaturedArtist) async throws(RequestFailure) -> FeaturingList {
        await log.record(.featuring(artist))
        return try await featuringReply(artist).get()
    }

    public func facts(trackID: String) async throws(RequestFailure) -> TrackFacts? {
        await log.record(.facts(trackID))
        return try await factsReply(trackID).get()
    }

    public func deleteTrack(id: String) async throws(RequestFailure) {
        await log.record(.delete(id))
        try await deleteReply(id).get()
    }

    public func retryDownload(trackID: String) async throws(RequestFailure) {
        await log.record(.retry(trackID))
        try await retryReply(trackID).get()
    }

    public func reacquire(trackID: String) async throws(RequestFailure) {
        await log.record(.reacquire(trackID))
        try await reacquireReply(trackID).get()
    }

    public func setTrackNumber(id: String, to number: Int) async throws(RequestFailure) {
        await log.record(.trackNumber(id, number))
        try await trackNumberReply(id, number).get()
    }
}

public actor FakePlaylistsServer: PlaylistsServer {
    public enum Call: Equatable, Sendable {
        case list(PlaylistListRequest)
        case detail(String)
        case create(String, String)
        case rename(String, String)
        case delete(String)
        case add([String], String)
        case remove([String], String)
        case reorder([String], String)
    }

    public let log = CallLog<Call>()

    private var listReply: Answer<PlaylistListRequest, GroupPage<Playlist>> = { _ in
        .success(GroupPage(items: [], total: 0))
    }
    private var detailReply: Answer<String, PlaylistDetail> = { _ in .failure(.offline) }
    private var createReply: Answer2<String, String, Playlist> = { name, _ in
        .success(Playlist(id: "new", name: name, trackCount: 0))
    }
    private var renameReply: Answer2<String, String, Playlist> = { id, name in
        .success(Playlist(id: id, name: name, trackCount: 0))
    }
    private var deleteReply: Answer<String, Void> = { _ in .success(()) }
    private var addReply: Answer2<[String], String, AddOutcome> = { ids, _ in
        .success(AddOutcome(added: ids.count, skipped: 0))
    }
    private var removeReply: Answer2<[String], String, Int> = { ids, _ in .success(ids.count) }
    private var reorderReply: Answer2<[String], String, Void> = { _, _ in .success(()) }

    public init() {}

    public func onReorder(_ reply: @escaping Answer2<[String], String, Void>) {
        reorderReply = reply
    }

    public func onList(_ reply: @escaping Answer<PlaylistListRequest, GroupPage<Playlist>>) {
        listReply = reply
    }

    public func onDetail(_ reply: @escaping Answer<String, PlaylistDetail>) {
        detailReply = reply
    }

    public func onCreate(_ reply: @escaping Answer2<String, String, Playlist>) {
        createReply = reply
    }

    public func onDelete(_ reply: @escaping Answer<String, Void>) {
        deleteReply = reply
    }

    public func onAdd(_ reply: @escaping Answer2<[String], String, AddOutcome>) {
        addReply = reply
    }

    public func list(
        _ request: PlaylistListRequest
    ) async throws(RequestFailure) -> GroupPage<Playlist> {
        await log.record(.list(request))
        return try await listReply(request).get()
    }

    public func detail(id: String) async throws(RequestFailure) -> PlaylistDetail {
        await log.record(.detail(id))
        return try await detailReply(id).get()
    }

    public func create(
        name: String,
        idempotencyKey: String
    ) async throws(RequestFailure) -> Playlist {
        await log.record(.create(name, idempotencyKey))
        return try await createReply(name, idempotencyKey).get()
    }

    public func rename(id: String, to name: String) async throws(RequestFailure) -> Playlist {
        await log.record(.rename(id, name))
        return try await renameReply(id, name).get()
    }

    public func delete(id: String) async throws(RequestFailure) {
        await log.record(.delete(id))
        try await deleteReply(id).get()
    }

    public func addTracks(
        _ trackIDs: [String],
        to playlistID: String
    ) async throws(RequestFailure) -> AddOutcome {
        await log.record(.add(trackIDs, playlistID))
        return try await addReply(trackIDs, playlistID).get()
    }

    public func onRemove(_ reply: @escaping Answer2<[String], String, Int>) {
        removeReply = reply
    }

    public func removeTracks(
        _ trackIDs: [String],
        from playlistID: String
    ) async throws(RequestFailure) -> Int {
        await log.record(.remove(trackIDs, playlistID))
        return try await removeReply(trackIDs, playlistID).get()
    }

    public func reorder(_ trackIDs: [String], in playlistID: String) async throws(RequestFailure) {
        await log.record(.reorder(trackIDs, playlistID))
        try await reorderReply(trackIDs, playlistID).get()
    }
}

public actor FakeMaintenanceServer: MaintenanceServer {
    public enum Call: Equatable, Sendable {
        case backfill(Int)
        case clearHistory
    }

    public let log = CallLog<Call>()

    private var backfillReply: Answer<Int, BackfillPage> = { _ in .failure(.offline) }
    private var clearReply: @Sendable () async -> Result<Void, RequestFailure> = { .success(()) }

    public init() {}

    public func onBackfill(_ reply: @escaping Answer<Int, BackfillPage>) {
        backfillReply = reply
    }

    public func onClear(_ reply: @escaping @Sendable () async -> Result<Void, RequestFailure>) {
        clearReply = reply
    }

    public func backfillFeatured(offset: Int) async throws(RequestFailure) -> BackfillPage {
        await log.record(.backfill(offset))
        return try await backfillReply(offset).get()
    }

    public func clearSearchHistory() async throws(RequestFailure) {
        await log.record(.clearHistory)
        try await clearReply().get()
    }
}
