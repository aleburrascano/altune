import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
final class Loader<Value: Sendable> {
    typealias NextRead = @Sendable (_ shown: Value) async throws(RequestFailure) -> Value?
    typealias ReadSink = @MainActor (_ value: Value, _ asked: ReadAsked) -> Void

    private(set) var state: Load<Value> = .loading
    private var more = MorePages.idle
    @ObservationIgnored private let onRead: ReadSink
    @ObservationIgnored private let hasNextPage: (Value) -> Bool

    @ObservationIgnored private let fetch:
        @Sendable (_ shown: Value?) async throws(RequestFailure) -> Value
    @ObservationIgnored private let fetchMore: NextRead
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let work: SearchWork
    @ObservationIgnored private let about: String?
    @ObservationIgnored private let reads: ReadQueue
    @ObservationIgnored private let loads = ReadSite<ReadEnded>()
    @ObservationIgnored private let refreshes = ReadSite<RequestFailure?>()
    @ObservationIgnored private let moreLoads = ReadSite<ReadEnded>()

    init(
        signals: SearchSignals,
        readCounter: ReadCounter,
        work: SearchWork,
        about: String?,
        onRead: @escaping ReadSink = { _, _ in },
        hasNextPage: @escaping (Value) -> Bool = { _ in false },
        _ fetch: @escaping @Sendable (_ shown: Value?) async throws(RequestFailure) -> Value,
        more fetchMore: @escaping NextRead = { _ in nil }
    ) {
        self.onRead = onRead
        self.hasNextPage = hasNextPage
        self.signals = signals
        reads = ReadQueue(readCounter: readCounter)
        self.work = work
        self.about = about
        self.fetchMore = fetchMore
        self.fetch = fetch
    }

    var value: Value? {
        state.value
    }

    func loadIfNeeded() async {
        guard state.value == nil else { return }
        await load()
    }

    func load() async {
        let before = state
        state = .loading
        let ended = await reads.run(at: loads) { asked in
            await readOnce(asked)
            return ReadEnded.read
        }
        state = ended.shown(state, before: before)
    }

    @discardableResult
    func refresh() async -> RequestFailure? {
        await read()
    }

    private func read() async -> RequestFailure? {
        await reads.run(at: refreshes) { asked in await readOnce(asked) }
    }

    @discardableResult
    private func readOnce(_ asked: ReadAsked) async -> RequestFailure? {
        do throws(RequestFailure) {
            let value = try await fetch(state.value)
            state = .loaded(value)
            more = more.after(reread: hasNextPage(value))
            onRead(value, asked)
            return nil
        } catch {
            if state.reports(error) { signals.report(work, about: about, error) }
            state = state.after(error)
            return error
        }
    }

    private func readMore() async {
        do throws(RequestFailure) {
            let value = try await nextPage()
            more = .idle
            guard let value else { return }
            state = .loaded(value)
        } catch {
            more = more.after(error, saying: Strings.Library.LoadMore.failed(reason:))
        }
    }

    private func nextPage() async throws(RequestFailure) -> Value? {
        guard let shown = state.value else { return nil }
        return try await fetchMore(shown)
    }
}

extension Loader where Value == HitList {
    static func tracks(
        of source: HitSource,
        hint: AlbumHint,
        in feature: SearchFeature,
        onRead: @escaping ReadSink
    ) -> Loader<HitList> {
        let detail = feature.servers.detail
        return Loader(
            signals: feature.signals, readCounter: feature.readCounter, work: .refreshAlbumTracks,
            about: source.reference, onRead: onRead
        ) { (_: HitList?) async throws(RequestFailure) -> HitList in
            try await detail.albumTracks(of: source, hint: hint)
        }
    }
}

extension Loader where Value == LibraryTrackPage {
    static func libraryTracks(
        _ filter: LibraryFilter,
        from detail: any DetailServer,
        signals: SearchSignals,
        readCounter: ReadCounter
    ) -> Loader<LibraryTrackPage> {
        Loader(
            signals: signals, readCounter: readCounter, work: filter.refreshWork,
            about: filter.subject, hasNextPage: \.hasMore
        ) { (shown: LibraryTrackPage?) async throws(RequestFailure) -> LibraryTrackPage in
            try await detail.libraryTracks(filter, LibraryPageRequest.rereading(shown))
        } more: { (shown: LibraryTrackPage) async throws(RequestFailure) -> LibraryTrackPage? in
            guard let next = shown.nextPage else { return nil }
            return shown.adding(try await detail.libraryTracks(filter, next))
        }
    }
}

extension Loader where Value == LibraryTrackPage {
    var view: LibraryTracksView {
        LibraryTracksView(state, more: more)
    }

    func rowAppeared(_ id: TrackID) async {
        guard more.asksNextPage(when: id, appearsIn: value) else { return }
        await loadMore()
    }

    func retryNextPage() async {
        await loadMore()
    }

    private func loadMore() async {
        guard more.canLoad(after: value) else { return }
        let before = more
        more = .loading
        let ended = await reads.run(at: moreLoads) { _ in
            await readMore()
            return ReadEnded.read
        }
        more = ended.shown(more, before: before)
    }
}
