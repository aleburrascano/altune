import AltuneShared
import Observation

@MainActor
@Observable
public final class Loader<Value: Sendable> {
    public private(set) var state: Load<Value> = .loading

    @ObservationIgnored private let fetch: @Sendable () async throws(RequestFailure) -> Value
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let work: SearchWork
    @ObservationIgnored private let about: String?
    @ObservationIgnored private var isRefreshing = false
    @ObservationIgnored private var readAgain = false
    @ObservationIgnored private var waiting: [CheckedContinuation<RequestFailure?, Never>] = []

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
        await fetchIntoState()
    }

    @discardableResult
    public func refresh() async -> RequestFailure? {
        guard state.value != nil else {
            await load()
            guard case .failed(let failure) = state else { return nil }
            return failure
        }
        guard !isRefreshing else {
            readAgain = true
            return await withCheckedContinuation { waiting.append($0) }
        }
        isRefreshing = true
        var failure: RequestFailure?
        repeat {
            readAgain = false
            failure = await readOnce()
        } while readAgain
        isRefreshing = false
        let done = waiting
        waiting = []
        for waiter in done { waiter.resume(returning: failure) }
        return failure
    }

    private func readOnce() async -> RequestFailure? {
        do throws(RequestFailure) {
            state = .loaded(try await fetch())
            return nil
        } catch {
            signals.report(work, about: about, error)
            return error == .cancelled ? nil : error
        }
    }

    private func fetchIntoState() async {
        do throws(RequestFailure) {
            state = .loaded(try await fetch())
        } catch .cancelled {
            state = .loading
        } catch {
            state = .failed(error)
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
