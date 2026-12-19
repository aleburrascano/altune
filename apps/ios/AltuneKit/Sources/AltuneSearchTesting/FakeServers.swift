import AltuneSearch
import AltuneShared
import AltuneTestSupport
import Foundation

public typealias SearchAnswer<Input: Sendable, Output: Sendable> =
    @Sendable (Input) async -> Result<Output, RequestFailure>

public actor FakeSearchServer: SearchServer {
    public enum Call: Equatable, Sendable {
        case search(SearchRequest)
        case suggest(String)
        case history
        case record(String)
        case clearHistory
        case unreleased(String)
    }

    public let log = CallLog<Call>()

    private var searchReply: SearchAnswer<SearchRequest, SearchPage> = { _ in .failure(.offline) }
    private var suggestReply: SearchAnswer<String, [Suggestion]> = { _ in .success([]) }
    private var historyReply: @Sendable () async -> Result<[HistoryEntry], RequestFailure> = {
        .success([])
    }
    private var recordReply: SearchAnswer<String, Void> = { _ in .success(()) }
    private var clearReply: @Sendable () async -> Result<Void, RequestFailure> = { .success(()) }
    private var unreleasedReply: SearchAnswer<String, [UnreleasedHit]> = { _ in .success([]) }

    public init() {}

    public func onSearch(_ reply: @escaping SearchAnswer<SearchRequest, SearchPage>) {
        searchReply = reply
    }

    public func onSearch(_ reply: @escaping @Sendable (SearchRequest) async -> SearchPage) {
        searchReply = { .success(await reply($0)) }
    }

    public func onSuggest(_ reply: @escaping SearchAnswer<String, [Suggestion]>) {
        suggestReply = reply
    }

    public func onSuggest(_ reply: @escaping @Sendable (String) async -> [Suggestion]) {
        suggestReply = { .success(await reply($0)) }
    }

    public func onHistory(
        _ reply: @escaping @Sendable () async -> Result<[HistoryEntry], RequestFailure>
    ) {
        historyReply = reply
    }

    public func onHistory(_ reply: @escaping @Sendable () async -> [HistoryEntry]) {
        historyReply = { .success(await reply()) }
    }

    public func onRecord(_ reply: @escaping SearchAnswer<String, Void>) {
        recordReply = reply
    }

    public func onClear(_ reply: @escaping @Sendable () async -> Result<Void, RequestFailure>) {
        clearReply = reply
    }

    public func onClear(_ reply: @escaping @Sendable () async -> Void) {
        clearReply = { .success(await reply()) }
    }

    public func onUnreleased(_ reply: @escaping SearchAnswer<String, [UnreleasedHit]>) {
        unreleasedReply = reply
    }

    public func onUnreleased(_ reply: @escaping @Sendable (String) async -> [UnreleasedHit]) {
        unreleasedReply = { .success(await reply($0)) }
    }

    public func search(_ request: SearchRequest) async throws(RequestFailure) -> SearchPage {
        await log.record(.search(request))
        return try await searchReply(request).get()
    }

    public func suggest(_ query: String) async throws(RequestFailure) -> [Suggestion] {
        await log.record(.suggest(query))
        return try await suggestReply(query).get()
    }

    public func history() async throws(RequestFailure) -> [HistoryEntry] {
        await log.record(.history)
        return try await historyReply().get()
    }

    public func record(query: String, _ writing: Writing) async throws(RequestFailure) {
        await log.record(.record(query))
        try await recordReply(query).get()
    }

    public func clearHistory(_ writing: Writing) async throws(RequestFailure) {
        await log.record(.clearHistory)
        try await clearReply().get()
    }

    public func unreleased(matching query: String) async throws(RequestFailure) -> [UnreleasedHit] {
        await log.record(.unreleased(query))
        return try await unreleasedReply(query).get()
    }
}

public actor FakeDetailServer: DetailServer {
    public enum Call: Equatable, Sendable {
        case albumTracks(HitSource, AlbumHint)
        case related(HitSource)
        case artistContent(HitSource)
        case artistUnreleased(HitSource, String, matching: String)
        case library(LibraryFilter)
        case releaseYear(EnrichmentLookup)
        case guestArtists(EnrichmentLookup)
        case wrongAlbum(WrongAlbumReport)
    }

    public let log = CallLog<Call>()

    public var albumTracksReply: Result<HitList, RequestFailure> = .success(HitList(items: []))
    public var relatedReply: Result<HitList, RequestFailure> = .success(HitList(items: []))
    public var contentReply: Result<ArtistContent, RequestFailure> = .success(
        ArtistContent(topTracks: HitList(items: []), albums: HitList(items: []))
    )
    public var unreleasedReply: Result<UnreleasedList, RequestFailure> = .success(
        UnreleasedList(items: [], isPending: false)
    )
    public var libraryReply: Result<LibraryTrackPage, RequestFailure> = .success(
        LibraryTrackPage(items: [], total: 0)
    )
    public var releaseYearReply: Result<Int?, RequestFailure> = .success(nil)
    public var guestArtistsReply: Result<[String], RequestFailure> = .success([])
    public var wrongAlbumReply: Result<Void, RequestFailure> = .success(())

    private var unreleasedByQuery: (@Sendable (String) -> Result<UnreleasedList, RequestFailure>)?
    private var unreleasedWhenAsked: (@Sendable (String) -> Result<UnreleasedList, RequestFailure>)?
    private var wrongAlbumGate: Gate?
    private var albumTracksGate: Gate?
    private var unreleasedGate: (query: String, gate: Gate)?
    private var unreleasedHoldsCancelled = false

    public init() {}

    public func set(releaseYear reply: Result<Int?, RequestFailure>) { releaseYearReply = reply }

    public func set(guestArtists reply: Result<[String], RequestFailure>) {
        guestArtistsReply = reply
    }

    public func set(wrongAlbum reply: Result<Void, RequestFailure>) { wrongAlbumReply = reply }

    public func holdWrongAlbum(behind gate: Gate) { wrongAlbumGate = gate }

    public func holdAlbumTracks(behind gate: Gate) { albumTracksGate = gate }

    public func holdUnreleased(
        matching query: String, behind gate: Gate, evenIfCancelled: Bool = false
    ) {
        unreleasedGate = (query, gate)
        unreleasedHoldsCancelled = evenIfCancelled
    }

    public func onUnreleased(
        _ reply: @escaping @Sendable (String) -> Result<UnreleasedList, RequestFailure>
    ) {
        unreleasedByQuery = reply
    }

    public func onUnreleasedAsked(
        _ reply: @escaping @Sendable (String) -> Result<UnreleasedList, RequestFailure>
    ) {
        unreleasedWhenAsked = reply
    }

    public func set(albumTracks reply: Result<HitList, RequestFailure>) {
        albumTracksReply = reply
    }

    public func set(related reply: Result<HitList, RequestFailure>) { relatedReply = reply }

    public func set(content reply: Result<ArtistContent, RequestFailure>) { contentReply = reply }

    public func set(unreleased reply: Result<UnreleasedList, RequestFailure>) {
        unreleasedReply = reply
    }

    public func set(library reply: Result<LibraryTrackPage, RequestFailure>) {
        libraryReply = reply
    }

    public func albumTracks(
        of source: HitSource,
        hint: AlbumHint
    ) async throws(RequestFailure) -> HitList {
        await log.record(.albumTracks(source, hint))
        await albumTracksGate?.pass()
        return try albumTracksReply.get()
    }

    public func relatedTracks(of source: HitSource) async throws(RequestFailure) -> HitList {
        await log.record(.related(source))
        return try relatedReply.get()
    }

    public func artistContent(of source: HitSource) async throws(RequestFailure) -> ArtistContent {
        await log.record(.artistContent(source))
        return try contentReply.get()
    }

    public func artistUnreleased(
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
        return try (asked ?? unreleasedByQuery?(query) ?? unreleasedReply).get()
    }

    public func releaseYear(of lookup: EnrichmentLookup) async throws(RequestFailure) -> Int? {
        await log.record(.releaseYear(lookup))
        return try releaseYearReply.get()
    }

    public func guestArtists(of lookup: EnrichmentLookup) async throws(RequestFailure) -> [String] {
        await log.record(.guestArtists(lookup))
        return try guestArtistsReply.get()
    }

    public func reportWrongAlbum(
        _ report: WrongAlbumReport, _ writing: Writing
    ) async throws(RequestFailure) {
        await log.record(.wrongAlbum(report))
        await wrongAlbumGate?.pass()
        try wrongAlbumReply.get()
    }

    public func libraryTracks(
        _ filter: LibraryFilter
    ) async throws(RequestFailure) -> LibraryTrackPage {
        await log.record(.library(filter))
        return try libraryReply.get()
    }
}

public actor FakeFavoritesServer: FavoritesServer {
    public enum Call: Equatable, Sendable {
        case list
        case add(FavoriteRef)
        case remove(FavoriteRef)
    }

    public let log = CallLog<Call>()

    private var entries: [FavoriteEntry] = []
    private var listFailure: RequestFailure?
    private var changeFailure: RequestFailure?
    private var changeGate: Gate?
    private var listGates: [Gate] = []
    private var isFull = false

    public init() {}

    public func holding(_ entries: [FavoriteEntry]) { self.entries = entries }
    public func failList(with failure: RequestFailure?) { listFailure = failure }
    public func failChanges(with failure: RequestFailure?) { changeFailure = failure }
    public func holdChanges(behind gate: Gate) { changeGate = gate }
    public func holdNextList(behind gate: Gate) { listGates.append(gate) }
    public func fillUp() { isFull = true }

    public func list() async throws(RequestFailure) -> FavoriteList {
        await log.record(.list)
        if let listFailure { throw listFailure }
        let answer = FavoriteList(entries: entries, total: entries.count)
        if !listGates.isEmpty { await listGates.removeFirst().pass() }
        return answer
    }

    public func add(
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

    public func remove(_ ref: FavoriteRef, _ writing: Writing) async throws(RequestFailure) {
        await log.record(.remove(ref))
        await changeGate?.pass()
        if let changeFailure { throw changeFailure }
        let removed = Self.entry(ref)
        entries.removeAll { Self.sameFavorite($0, removed) }
    }

    public static func entry(_ ref: FavoriteRef) -> FavoriteEntry {
        FavoriteEntry(key: key(kind: ref.kind, title: ref.title, subtitle: ref.subtitle), ref: ref)
    }

    public static func key(kind: HitKind, title: String, subtitle: String?) -> FavoriteKey {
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

public actor FakeLibraryServer: LibraryServer {
    public enum Call: Equatable, Sendable {
        case add(NewTrack)
        case retry(TrackID)
    }

    public let log = CallLog<Call>()
    public let concurrency = Concurrency()

    private var failure: RequestFailure?
    private var failingTitles: Set<String> = []
    private var gate: Gate?
    private var retryOutcome = RetryOutcome.started

    public init() {}

    public func fail(with failure: RequestFailure?) { self.failure = failure }
    public func failAdding(titles: Set<String>) { failingTitles = titles }
    public func hold(behind gate: Gate) { self.gate = gate }
    public func answerRetries(with outcome: RetryOutcome) { retryOutcome = outcome }

    public func addTrack(
        _ track: NewTrack, _ writing: Writing
    ) async throws(RequestFailure) -> SavedTrack {
        await concurrency.enter()
        await log.record(.add(track))
        await gate?.pass()
        await concurrency.leave()
        if let failure { throw failure }
        if failingTitles.contains(track.title) { throw .refused(.server) }
        return SavedTrack(id: "saved-1", status: .pending)
    }

    public func retryDownload(
        trackID: TrackID, _ writing: Writing
    ) async throws(RequestFailure) -> RetryOutcome {
        await log.record(.retry(trackID))
        await gate?.pass()
        if let failure { throw failure }
        return retryOutcome
    }
}

public final class RecordingPlayback: PlaybackPort, @unchecked Sendable {
    private let lock = NSLock()
    private var played: [PlayRequest] = []
    private let outcome: PlayOutcome

    public init(outcome: PlayOutcome = PlayOutcome(started: false, notice: "player coming")) {
        self.outcome = outcome
    }

    public var requests: [PlayRequest] {
        lock.withLock { played }
    }

    public func play(_ request: PlayRequest) -> PlayOutcome {
        lock.withLock { played.append(request) }
        return outcome
    }
}
