import AltuneSearch
import AltuneShared
import AltuneTestSupport
import Foundation

package typealias SearchAnswer<Input: Sendable, Output: Sendable> =
    @Sendable (Input) async -> Result<Output, RequestFailure>

package actor FakeSearchServer: SearchServer {
    package enum Call: Equatable, Sendable {
        case search(SearchRequest)
        case suggest(String)
        case history
        case record(String)
        case clearHistory
        case unreleased(String)
    }

    package let log = CallLog<Call>()

    private var searchReply: SearchAnswer<SearchRequest, SearchPage> = { _ in .failure(.offline) }
    private var suggestReply: SearchAnswer<String, [Suggestion]> = { _ in .success([]) }
    private var historyReply: @Sendable () async -> Result<[HistoryEntry], RequestFailure> = {
        .success([])
    }
    private var recordReply: SearchAnswer<String, Void> = { _ in .success(()) }
    private var clearReply: @Sendable () async -> Result<Void, RequestFailure> = { .success(()) }
    private var unreleasedReply: SearchAnswer<String, [UnreleasedHit]> = { _ in .success([]) }

    package init() {}

    package func onSearch(_ reply: @escaping SearchAnswer<SearchRequest, SearchPage>) {
        searchReply = reply
    }

    package func onSearch(_ reply: @escaping @Sendable (SearchRequest) async -> SearchPage) {
        searchReply = { .success(await reply($0)) }
    }

    package func onSuggest(_ reply: @escaping SearchAnswer<String, [Suggestion]>) {
        suggestReply = reply
    }

    package func onSuggest(_ reply: @escaping @Sendable (String) async -> [Suggestion]) {
        suggestReply = { .success(await reply($0)) }
    }

    package func onHistory(
        _ reply: @escaping @Sendable () async -> Result<[HistoryEntry], RequestFailure>
    ) {
        historyReply = reply
    }

    package func onHistory(_ reply: @escaping @Sendable () async -> [HistoryEntry]) {
        historyReply = { .success(await reply()) }
    }

    package func onRecord(_ reply: @escaping SearchAnswer<String, Void>) {
        recordReply = reply
    }

    package func onClear(_ reply: @escaping @Sendable () async -> Result<Void, RequestFailure>) {
        clearReply = reply
    }

    package func onClear(_ reply: @escaping @Sendable () async -> Void) {
        clearReply = { .success(await reply()) }
    }

    package func onUnreleased(_ reply: @escaping SearchAnswer<String, [UnreleasedHit]>) {
        unreleasedReply = reply
    }

    package func onUnreleased(_ reply: @escaping @Sendable (String) async -> [UnreleasedHit]) {
        unreleasedReply = { .success(await reply($0)) }
    }

    package func search(_ request: SearchRequest) async throws(RequestFailure) -> SearchPage {
        await log.record(.search(request))
        return try await searchReply(request).get()
    }

    package func suggest(_ query: Query) async throws(RequestFailure) -> [Suggestion] {
        await log.record(.suggest(query.text))
        return try await suggestReply(query.text).get()
    }

    package func history() async throws(RequestFailure) -> [HistoryEntry] {
        await log.record(.history)
        return try await historyReply().get()
    }

    package func record(query: Query, _ writing: Writing) async throws(RequestFailure) {
        await log.record(.record(query.text))
        try await recordReply(query.text).get()
    }

    package func clearHistory(_ writing: Writing) async throws(RequestFailure) {
        await log.record(.clearHistory)
        try await clearReply().get()
    }

    package func unreleased(
        matching query: Query
    ) async throws(RequestFailure) -> [UnreleasedHit] {
        await log.record(.unreleased(query.text))
        return try await unreleasedReply(query.text).get()
    }
}

package actor FakeDetailServer: DetailServer {
    package enum Call: Equatable, Sendable {
        case albumTracks(HitSource, AlbumHint)
        case related(HitSource)
        case artistContent(HitSource)
        case artistUnreleased(HitSource, String, matching: String)
        case unreleasedCancelled(matching: String)
        case library(LibraryFilter)
        case releaseYear(EnrichmentLookup)
        case guestArtists(EnrichmentLookup)
        case wrongAlbum(WrongAlbumReport)
    }

    package let log = CallLog<Call>()

    package var albumTracksReply: Result<HitList, RequestFailure> = .success(HitList(items: []))
    package var relatedReply: Result<HitList, RequestFailure> = .success(HitList(items: []))
    package var contentReply: Result<ArtistContent, RequestFailure> = .success(
        ArtistContent(topTracks: HitList(items: []), albums: HitList(items: []))
    )
    package var unreleasedReply: Result<UnreleasedList, RequestFailure> = .success(
        UnreleasedList(items: [])
    )
    package var libraryReply: Result<LibraryTrackPage, RequestFailure> = .success(
        LibraryTrackPage(items: [], total: 0)
    )
    package var releaseYearReply: Result<Int?, RequestFailure> = .success(nil)
    package var guestArtistsReply: Result<[String], RequestFailure> = .success([])
    package var wrongAlbumReply: Result<Void, RequestFailure> = .success(())

    private var unreleasedByQuery: (@Sendable (String) -> Result<UnreleasedList, RequestFailure>)?
    private var unreleasedWhenAsked: (@Sendable (String) -> Result<UnreleasedList, RequestFailure>)?
    private var wrongAlbumGate: Gate?
    private var albumTracksGate: Gate?
    private var libraryGate: Gate?
    private var unreleasedGate: (query: String, gate: Gate)?
    private var unreleasedHoldsCancelled = false

    package init() {}

    package func set(releaseYear reply: Result<Int?, RequestFailure>) { releaseYearReply = reply }

    package func set(guestArtists reply: Result<[String], RequestFailure>) {
        guestArtistsReply = reply
    }

    package func set(wrongAlbum reply: Result<Void, RequestFailure>) { wrongAlbumReply = reply }

    package func holdWrongAlbum(behind gate: Gate) { wrongAlbumGate = gate }

    package func holdAlbumTracks(behind gate: Gate) { albumTracksGate = gate }
    package func holdLibrary(behind gate: Gate) { libraryGate = gate }

    package func holdUnreleased(
        matching query: String, behind gate: Gate, evenIfCancelled: Bool = false
    ) {
        unreleasedGate = (query, gate)
        unreleasedHoldsCancelled = evenIfCancelled
    }

    package func onUnreleased(
        _ reply: @escaping @Sendable (String) -> Result<UnreleasedList, RequestFailure>
    ) {
        unreleasedByQuery = reply
    }

    package func onUnreleasedAsked(
        _ reply: @escaping @Sendable (String) -> Result<UnreleasedList, RequestFailure>
    ) {
        unreleasedWhenAsked = reply
    }

    package func set(albumTracks reply: Result<HitList, RequestFailure>) {
        albumTracksReply = reply
    }

    package func set(related reply: Result<HitList, RequestFailure>) { relatedReply = reply }

    package func set(content reply: Result<ArtistContent, RequestFailure>) { contentReply = reply }

    package func set(unreleased reply: Result<UnreleasedList, RequestFailure>) {
        unreleasedReply = reply
    }

    package func set(library reply: Result<LibraryTrackPage, RequestFailure>) {
        libraryReply = reply
    }

    package func albumTracks(
        of source: HitSource,
        hint: AlbumHint
    ) async throws(RequestFailure) -> HitList {
        await log.record(.albumTracks(source, hint))
        await albumTracksGate?.pass()
        return try albumTracksReply.get()
    }

    package func relatedTracks(of source: HitSource) async throws(RequestFailure) -> HitList {
        await log.record(.related(source))
        return try relatedReply.get()
    }

    package func artistContent(of source: HitSource) async throws(RequestFailure) -> ArtistContent {
        await log.record(.artistContent(source))
        return try contentReply.get()
    }

    package func artistUnreleased(
        of source: HitSource,
        artistName: String,
        matching query: String
    ) async throws(RequestFailure) -> UnreleasedList {
        await log.record(.artistUnreleased(source, artistName, matching: query))
        let asked = unreleasedWhenAsked?(query)
        if let held = unreleasedGate, held.query == query {
            if unreleasedHoldsCancelled {
                await held.gate.passEvenIfCancelled()
            } else {
                await held.gate.pass()
            }
        }
        if Task.isCancelled { await log.record(.unreleasedCancelled(matching: query)) }
        return try (asked ?? unreleasedByQuery?(query) ?? unreleasedReply).get()
    }

    package func releaseYear(of lookup: EnrichmentLookup) async throws(RequestFailure) -> Int? {
        await log.record(.releaseYear(lookup))
        return try releaseYearReply.get()
    }

    package func guestArtists(
        of lookup: EnrichmentLookup
    ) async throws(RequestFailure) -> [String] {
        await log.record(.guestArtists(lookup))
        return try guestArtistsReply.get()
    }

    package func reportWrongAlbum(
        _ report: WrongAlbumReport, _ writing: Writing
    ) async throws(RequestFailure) {
        await log.record(.wrongAlbum(report))
        await wrongAlbumGate?.pass()
        try wrongAlbumReply.get()
    }

    package func libraryTracks(
        _ filter: LibraryFilter,
        _ page: LibraryPageRequest
    ) async throws(RequestFailure) -> LibraryTrackPage {
        await log.record(.library(filter))
        await libraryGate?.pass()
        let library = try libraryReply.get()
        let start = min(page.offset, library.items.count)
        let end = min(start + page.limit, library.items.count)
        return LibraryTrackPage(items: Array(library.items[start..<end]), total: library.total)
    }
}

package actor FakeFavoritesServer: FavoritesServer {
    package enum Call: Equatable, Sendable {
        case list
        case add(FavoriteRef)
        case remove(FavoriteRef)
    }

    package let log = CallLog<Call>()

    private var entries: [FavoriteEntry] = []
    private var listFailure: RequestFailure?
    private var changeFailure: RequestFailure?
    private var changeGate: Gate?
    private var listGates: [Gate] = []
    private var isFull = false

    package init() {}

    package func holding(_ entries: [FavoriteEntry]) { self.entries = entries }
    package func failList(with failure: RequestFailure?) { listFailure = failure }
    package func failChanges(with failure: RequestFailure?) { changeFailure = failure }
    package func holdChanges(behind gate: Gate) { changeGate = gate }
    package func holdNextList(behind gate: Gate) { listGates.append(gate) }
    package func fillUp() { isFull = true }

    package func list() async throws(RequestFailure) -> FavoriteList {
        await log.record(.list)
        if let listFailure { throw listFailure }
        let answer = FavoriteList(entries: entries, total: entries.count)
        if !listGates.isEmpty { await listGates.removeFirst().pass() }
        return answer
    }

    package func add(
        _ ref: FavoriteRef, _ writing: Writing
    ) async throws(RequestFailure) -> FavoriteAddOutcome {
        await log.record(.add(ref))
        await changeGate?.pass()
        if let changeFailure { throw changeFailure }
        guard !Self.matchText(ref.title).isEmpty else { throw .refused(.rejected) }
        let entry = Self.entry(ref)
        if let index = entries.firstIndex(where: { Self.sameFavorite($0, entry) }) {
            entries[index] = entry
            return .added
        }
        if isFull { return .full }
        entries.insert(entry, at: 0)
        return .added
    }

    package func remove(_ ref: FavoriteRef, _ writing: Writing) async throws(RequestFailure) {
        await log.record(.remove(ref))
        await changeGate?.pass()
        if let changeFailure { throw changeFailure }
        let removed = Self.entry(ref)
        entries.removeAll { Self.sameFavorite($0, removed) }
    }

    package static func entry(_ ref: FavoriteRef) -> FavoriteEntry {
        FavoriteEntry(key: key(kind: ref.kind, title: ref.title, subtitle: ref.subtitle), ref: ref)
    }

    package static func key(kind: HitKind, title: String, subtitle: String?) -> FavoriteKey {
        guard kind != .artist else { return FavoriteKey(matchText(title)) }
        return FavoriteKey(matchText(subtitle ?? "") + "|" + matchText(title))
    }

    private static func sameFavorite(_ left: FavoriteEntry, _ right: FavoriteEntry) -> Bool {
        left.key == right.key && storedKind(left.ref) == storedKind(right.ref)
    }

    private static func storedKind(_ ref: FavoriteRef) -> String {
        ref.section.map { "\($0)" } ?? "\(ref.kind)"
    }

    private static func matchText(_ text: String) -> String {
        text.folding(options: [.caseInsensitive, .diacriticInsensitive], locale: nil)
            .split(whereSeparator: \.isWhitespace)
            .joined(separator: " ")
    }
}

package actor FakeLibraryServer: LibraryServer {
    package enum Call: Equatable, Sendable {
        case add(AddedTrack)
        case retry(TrackID)
    }

    package let log = CallLog<Call>()
    package let concurrency = Concurrency()

    private var failure: RequestFailure?
    private var failingTitles: Set<String> = []
    private var gate: Gate?
    private var retryOutcome = RetryOutcome.started

    package init() {}

    package func fail(with failure: RequestFailure?) { self.failure = failure }
    package func failAdding(titles: Set<String>) { failingTitles = titles }
    package func hold(behind gate: Gate) { self.gate = gate }
    package func answerRetries(with outcome: RetryOutcome) { retryOutcome = outcome }

    package func addTrack(
        _ track: NewTrack, _ writing: Writing
    ) async throws(RequestFailure) -> SavedTrack {
        await concurrency.enter()
        await log.record(.add(AddedTrack(track)))
        await gate?.pass()
        await concurrency.leave()
        if let failure { throw failure }
        if failingTitles.contains(track.title) { throw .refused(.server) }
        return SavedTrack(id: "saved-1", status: .pending)
    }

    package func retryDownload(
        trackID: TrackID, _ writing: Writing
    ) async throws(RequestFailure) -> RetryOutcome {
        await log.record(.retry(trackID))
        await gate?.pass()
        if let failure { throw failure }
        return retryOutcome
    }
}
