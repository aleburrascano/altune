import AltuneSearch
import Foundation

actor FakeSearchServer: SearchServer {
    enum Call: Equatable, Sendable {
        case search(SearchRequest)
        case suggest(String)
        case history
        case record(String)
        case clearHistory
        case unreleased(String)
    }

    let log = CallLog<Call>()

    private var searchReply: @Sendable (SearchRequest) async -> Result<SearchPage, SearchFailure> =
        { _ in .failure(.offline) }
    private var suggestReply: @Sendable (String) async -> Result<[Suggestion], SearchFailure> =
        { _ in .success([]) }
    private var historyReply: @Sendable () async -> Result<[HistoryEntry], SearchFailure> =
        { .success([]) }
    private var recordReply: @Sendable (String) async -> Result<Void, SearchFailure> =
        { _ in .success(()) }
    private var clearReply: @Sendable () async -> Result<Void, SearchFailure> = { .success(()) }
    private var unreleasedReply:
        @Sendable (String) async -> Result<[UnreleasedHit], SearchFailure> =
            { _ in .success([]) }

    func onSearch(
        _ reply: @escaping @Sendable (SearchRequest) async -> Result<SearchPage, SearchFailure>
    ) {
        searchReply = reply
    }

    func onSearch(_ reply: @escaping @Sendable (SearchRequest) async -> SearchPage) {
        searchReply = { .success(await reply($0)) }
    }

    func onSuggest(
        _ reply: @escaping @Sendable (String) async -> Result<[Suggestion], SearchFailure>
    ) {
        suggestReply = reply
    }

    func onSuggest(_ reply: @escaping @Sendable (String) async -> [Suggestion]) {
        suggestReply = { .success(await reply($0)) }
    }

    func onHistory(_ reply: @escaping @Sendable () async -> Result<[HistoryEntry], SearchFailure>) {
        historyReply = reply
    }

    func onHistory(_ reply: @escaping @Sendable () async -> [HistoryEntry]) {
        historyReply = { .success(await reply()) }
    }

    func onRecord(_ reply: @escaping @Sendable (String) async -> Result<Void, SearchFailure>) {
        recordReply = reply
    }

    func onClear(_ reply: @escaping @Sendable () async -> Result<Void, SearchFailure>) {
        clearReply = reply
    }

    func onClear(_ reply: @escaping @Sendable () async -> Void) {
        clearReply = { .success(await reply()) }
    }

    func onUnreleased(
        _ reply: @escaping @Sendable (String) async -> Result<[UnreleasedHit], SearchFailure>
    ) {
        unreleasedReply = reply
    }

    func onUnreleased(_ reply: @escaping @Sendable (String) async -> [UnreleasedHit]) {
        unreleasedReply = { .success(await reply($0)) }
    }

    func search(_ request: SearchRequest) async throws(SearchFailure) -> SearchPage {
        await log.record(.search(request))
        return try await searchReply(request).get()
    }

    func suggest(_ query: String) async throws(SearchFailure) -> [Suggestion] {
        await log.record(.suggest(query))
        return try await suggestReply(query).get()
    }

    func history() async throws(SearchFailure) -> [HistoryEntry] {
        await log.record(.history)
        return try await historyReply().get()
    }

    func record(query: String) async throws(SearchFailure) {
        await log.record(.record(query))
        try await recordReply(query).get()
    }

    func clearHistory() async throws(SearchFailure) {
        await log.record(.clearHistory)
        try await clearReply().get()
    }

    func unreleased(matching query: String) async throws(SearchFailure) -> [UnreleasedHit] {
        await log.record(.unreleased(query))
        return try await unreleasedReply(query).get()
    }
}

actor FakeDetailServer: DetailServer {
    enum Call: Equatable, Sendable {
        case albumTracks(HitSource, AlbumHint)
        case related(HitSource)
        case artistContent(HitSource)
        case artistUnreleased(HitSource, String)
        case library(LibraryFilter)
    }

    let log = CallLog<Call>()

    var albumTracksReply: Result<HitList, SearchFailure> = .success(HitList(items: []))
    var relatedReply: Result<HitList, SearchFailure> = .success(HitList(items: []))
    var contentReply: Result<ArtistContent, SearchFailure> = .success(
        ArtistContent(topTracks: HitList(items: []), albums: HitList(items: []))
    )
    var unreleasedReply: Result<UnreleasedList, SearchFailure> = .success(
        UnreleasedList(items: [], isPending: false)
    )
    var libraryReply: Result<LibraryTrackPage, SearchFailure> = .success(
        LibraryTrackPage(items: [], total: 0, hasMore: false)
    )

    func set(albumTracks reply: Result<HitList, SearchFailure>) { albumTracksReply = reply }
    func set(related reply: Result<HitList, SearchFailure>) { relatedReply = reply }
    func set(content reply: Result<ArtistContent, SearchFailure>) { contentReply = reply }
    func set(unreleased reply: Result<UnreleasedList, SearchFailure>) { unreleasedReply = reply }
    func set(library reply: Result<LibraryTrackPage, SearchFailure>) { libraryReply = reply }

    func albumTracks(of source: HitSource, hint: AlbumHint) async throws(SearchFailure) -> HitList {
        await log.record(.albumTracks(source, hint))
        return try albumTracksReply.get()
    }

    func relatedTracks(of source: HitSource) async throws(SearchFailure) -> HitList {
        await log.record(.related(source))
        return try relatedReply.get()
    }

    func artistContent(of source: HitSource) async throws(SearchFailure) -> ArtistContent {
        await log.record(.artistContent(source))
        return try contentReply.get()
    }

    func artistUnreleased(
        of source: HitSource,
        artistName: String
    ) async throws(SearchFailure) -> UnreleasedList {
        await log.record(.artistUnreleased(source, artistName))
        return try unreleasedReply.get()
    }

    func libraryTracks(_ filter: LibraryFilter) async throws(SearchFailure) -> LibraryTrackPage {
        await log.record(.library(filter))
        return try libraryReply.get()
    }
}

actor FakeFavoritesServer: FavoritesServer {
    enum Call: Equatable, Sendable {
        case list
        case add(FavoriteRef)
        case remove(FavoriteRef)
    }

    let log = CallLog<Call>()

    private var entries: [FavoriteEntry] = []
    private var listFailure: SearchFailure?
    private var changeFailure: SearchFailure?
    private var changeGate: Gate?

    func holding(_ entries: [FavoriteEntry]) { self.entries = entries }
    func failList(with failure: SearchFailure?) { listFailure = failure }
    func failChanges(with failure: SearchFailure?) { changeFailure = failure }
    func holdChanges(behind gate: Gate) { changeGate = gate }

    func list() async throws(SearchFailure) -> [FavoriteEntry] {
        await log.record(.list)
        if let listFailure { throw listFailure }
        return entries
    }

    func add(_ ref: FavoriteRef) async throws(SearchFailure) {
        await log.record(.add(ref))
        await changeGate?.pass()
        if let changeFailure { throw changeFailure }
        entries.append(
            FavoriteEntry(
                key: "fav-\(ref.title)",
                kind: ref.kind,
                title: ref.title,
                subtitle: ref.subtitle,
                imageURL: ref.imageURL
            )
        )
    }

    func remove(_ ref: FavoriteRef) async throws(SearchFailure) {
        await log.record(.remove(ref))
        await changeGate?.pass()
        if let changeFailure { throw changeFailure }
        entries.removeAll { $0.title == ref.title }
    }
}

actor FakeLibraryServer: LibraryServer {
    enum Call: Equatable, Sendable {
        case add(NewTrack)
        case retry(String)
    }

    let log = CallLog<Call>()

    private var failure: SearchFailure?
    private var gate: Gate?

    func fail(with failure: SearchFailure?) { self.failure = failure }
    func hold(behind gate: Gate) { self.gate = gate }

    func addTrack(_ track: NewTrack) async throws(SearchFailure) -> SavedTrack {
        await log.record(.add(track))
        await gate?.pass()
        if let failure { throw failure }
        return SavedTrack(id: "saved-1", status: .pending)
    }

    func retryDownload(trackID: String) async throws(SearchFailure) {
        await log.record(.retry(trackID))
        await gate?.pass()
        if let failure { throw failure }
    }
}

final class RecordingPlayback: PlaybackPort, @unchecked Sendable {
    private let lock = NSLock()
    private var played: [PlayRequest] = []
    private let outcome: PlayOutcome

    init(outcome: PlayOutcome = PlayOutcome(started: false, notice: "player coming")) {
        self.outcome = outcome
    }

    var requests: [PlayRequest] {
        lock.withLock { played }
    }

    func play(_ request: PlayRequest) -> PlayOutcome {
        lock.withLock { played.append(request) }
        return outcome
    }
}
