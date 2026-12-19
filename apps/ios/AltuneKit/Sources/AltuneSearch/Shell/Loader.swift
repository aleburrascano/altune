import AltuneShared
import Observation

@MainActor
@Observable
public final class Loader<Value: Sendable> {
    public private(set) var state: Load<Value> = .loading
    @ObservationIgnored package var onRead: (@MainActor (Value) -> Void)?

    @ObservationIgnored private let fetch: @Sendable () async throws(RequestFailure) -> Value
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let work: SearchWork
    @ObservationIgnored private let about: String?
    @ObservationIgnored private let reads = ReadQueue()

    package init(
        signals: SearchSignals,
        work: SearchWork,
        about: String?,
        _ fetch: @escaping @Sendable () async throws(RequestFailure) -> Value
    ) {
        self.signals = signals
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
        state = .loading
        _ = await read()
    }

    @discardableResult
    public func refresh() async -> RequestFailure? {
        await read()
    }

    private func read() async -> RequestFailure? {
        await reads.run { await readOnce() }
    }

    private func readOnce() async -> RequestFailure? {
        let shown = state.value != nil
        do throws(RequestFailure) {
            let value = try await fetch()
            state = .loaded(value)
            onRead?(value)
            return nil
        } catch {
            switch ReadFailure(error, isShowingValue: shown) {
            case .cancelled: if !shown { state = .loading }
            case .reported: signals.report(work, about: about, error)
            case .shown: state = .failed(error)
            }
            return error
        }
    }
}

extension Loader where Value == LibraryTrackPage {
    static func libraryTracks(
        _ filter: LibraryFilter, from detail: any DetailServer, signals: SearchSignals
    ) -> Loader<LibraryTrackPage> {
        Loader(signals: signals, work: filter.refreshWork, about: filter.subject) {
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
