import AltuneShared
import Observation

@MainActor
@Observable
public final class Loader<Value: Sendable> {
    public private(set) var state: Load<Value> = .loading
    @ObservationIgnored package var onRead: (@MainActor (Value, ReadAsked) -> Void)?

    @ObservationIgnored private let fetch: @Sendable () async throws(RequestFailure) -> Value
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let work: SearchWork
    @ObservationIgnored private let about: String?
    @ObservationIgnored private let reads: ReadQueue

    package init(
        signals: SearchSignals,
        readClock: ReadClock,
        work: SearchWork,
        about: String?,
        _ fetch: @escaping @Sendable () async throws(RequestFailure) -> Value
    ) {
        self.signals = signals
        reads = ReadQueue(readClock: readClock)
        self.work = work
        self.about = about
        self.fetch = fetch
    }

    package var waitingReads: Int {
        reads.waiting
    }

    public var value: Value? {
        state.value
    }

    public func loadIfNeeded() async {
        guard state.value == nil else { return }
        await load()
    }

    public func load() async {
        let before = state
        state = .loading
        let ended = await reads.run { asked in
            await readOnce(asked)
            return ReadEnded.read
        }
        state = ended.shown(state, before: before)
    }

    @discardableResult
    public func refresh() async -> RequestFailure? {
        await read()
    }

    private func read() async -> RequestFailure? {
        await reads.run { asked in await readOnce(asked) }
    }

    @discardableResult
    private func readOnce(_ asked: ReadAsked) async -> RequestFailure? {
        do throws(RequestFailure) {
            let value = try await fetch()
            state = .loaded(value)
            onRead?(value, asked)
            return nil
        } catch {
            if state.reports(error) { signals.report(work, about: about, error) }
            state = state.after(error)
            return error
        }
    }
}

extension Loader where Value == HitList {
    static func tracks(
        of source: HitSource,
        hint: AlbumHint,
        from detail: any DetailServer,
        signals: SearchSignals,
        readClock: ReadClock
    ) -> Loader<HitList> {
        Loader(
            signals: signals, readClock: readClock, work: .refreshAlbumTracks,
            about: source.reference
        ) {
            () async throws(RequestFailure) -> HitList in
            try await detail.albumTracks(of: source, hint: hint)
        }
    }
}

extension Loader where Value == LibraryTrackPage {
    static func libraryTracks(
        _ filter: LibraryFilter,
        from detail: any DetailServer,
        signals: SearchSignals,
        readClock: ReadClock
    ) -> Loader<LibraryTrackPage> {
        Loader(
            signals: signals, readClock: readClock, work: filter.refreshWork,
            about: filter.subject
        ) {
            () async throws(RequestFailure) -> LibraryTrackPage in
            try await detail.libraryTracks(filter)
        }
    }
}

extension Loader where Value == LibraryTrackPage {
    public var view: LibraryTracksView {
        LibraryTracksView(state)
    }
}
