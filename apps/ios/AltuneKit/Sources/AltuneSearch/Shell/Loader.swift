import AltuneShared
import Observation

@MainActor
@Observable
public final class Loader<Value: Sendable> {
    public private(set) var state: Load<Value> = .loading
    package private(set) var waitingReads = 0
    @ObservationIgnored package var onRead: (@MainActor (Value) -> Void)?

    @ObservationIgnored private let fetch: @Sendable () async throws(RequestFailure) -> Value
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let work: SearchWork
    @ObservationIgnored private let about: String?
    @ObservationIgnored private var isReading = false
    @ObservationIgnored private var turns: [CheckedContinuation<Void, Never>] = []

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
        if isReading {
            waitingReads += 1
            await withCheckedContinuation { turns.append($0) }
            waitingReads -= 1
        }
        isReading = true
        let failure = await readOnce()
        if turns.isEmpty {
            isReading = false
        } else {
            turns.removeFirst().resume()
        }
        return failure
    }

    private func readOnce() async -> RequestFailure? {
        let shown = state.value != nil
        do throws(RequestFailure) {
            let value = try await fetch()
            state = .loaded(value)
            onRead?(value)
            return nil
        } catch .cancelled {
            if !shown { state = .loading }
            return .cancelled
        } catch {
            if shown {
                signals.report(work, about: about, error)
            } else {
                state = .failed(error)
            }
            return error
        }
    }
}

extension Loader where Value == LibraryTrackPage {
    static func libraryTracks(
        _ filter: LibraryFilter, from detail: any DetailServer, signals: SearchSignals
    ) -> Loader<LibraryTrackPage> {
        let (work, key): (SearchWork, String) =
            switch filter {
            case .album(let identityKey): (.refreshAlbumLibrary, identityKey.value)
            case .artist(let identityKey): (.refreshArtistLibrary, identityKey.value)
            }
        return Loader(signals: signals, work: work, about: key) {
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
