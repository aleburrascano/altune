import AltuneShared
import Foundation
import Observation

@MainActor
@Observable
public final class Loader<Value: Sendable> {
    public private(set) var state: Load<Value> = .loading

    @ObservationIgnored private let fetch: @Sendable () async throws(RequestFailure) -> Value
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let work: SearchWork
    @ObservationIgnored private let about: String?

    init(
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

    public func refresh() async {
        guard state.value != nil else { return await load() }
        do throws(RequestFailure) {
            state = .loaded(try await fetch())
        } catch {
            signals.report(work, about: about, error)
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
            case .album(let identityKey): (.refreshAlbumLibrary, identityKey)
            case .artist(let identityKey): (.refreshArtistLibrary, identityKey)
            }
        return Loader(signals: signals, work: work, about: key) {
            () async throws(RequestFailure) -> LibraryTrackPage in
            try await detail.libraryTracks(filter)
        }
    }
}

@MainActor
final class AcquisitionPoll {
    static let interval: TimeInterval = 5
    static let budgetSeconds: TimeInterval = 180
    static let maximumLooks = Int(budgetSeconds / interval)

    private let clock: any WallClock
    private var task: Task<Void, Never>?

    init(clock: any WallClock) {
        self.clock = clock
    }

    func start(
        while isAcquiring: @escaping @MainActor @Sendable () -> Bool,
        refresh: @escaping @MainActor @Sendable () async -> Void
    ) {
        guard task == nil, isAcquiring() else { return }
        task = Task { [weak self, clock] in
            var looks = 0
            while !Task.isCancelled, isAcquiring(), looks < Self.maximumLooks {
                guard await clock.pause(seconds: Self.interval) else { return }
                await refresh()
                looks += 1
            }
            if !Task.isCancelled { self?.task = nil }
        }
    }

    func stop() {
        task?.cancel()
        task = nil
    }

    func finished() async {
        await task?.value
    }
}
