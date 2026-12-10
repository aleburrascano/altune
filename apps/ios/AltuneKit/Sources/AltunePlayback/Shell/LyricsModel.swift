import AltuneShared
import Foundation
import Observation

/// The lyrics of the track that is playing. Asking for the same title and artist again within a
/// day answers from memory; a failure is not remembered, so "try again" asks the server again.
@MainActor
@Observable
public final class LyricsModel {
    /// Nil while no track is chosen.
    public private(set) var state: Load<Lyrics>?

    static let cacheLifetime: TimeInterval = 24 * 60 * 60
    static let maxCached = 50

    @ObservationIgnored private let server: any LyricsServer
    @ObservationIgnored private let clock: any WallClock
    @ObservationIgnored private var cache: [LyricsRequest: (lyrics: Lyrics, storedAt: Date)] = [:]
    @ObservationIgnored private var requested: LyricsRequest?
    @ObservationIgnored private var task: Task<Void, Never>?

    public init(server: any LyricsServer, clock: any WallClock) {
        self.server = server
        self.clock = clock
    }

    /// The lyrics once they have loaded.
    public var loaded: Lyrics? {
        state?.value
    }

    /// Which view the lyrics screen shows.
    public var view: LyricsView {
        LyricsRules.view(
            loading: state?.isLoading == true,
            failed: state?.isFailed == true,
            lyrics: state?.value)
    }

    /// The line being sung at a position, or `-1`.
    public func activeLine(positionMs: Int?) -> Int {
        LyricsRules.activeLine(in: state?.value?.syncedLines ?? [], positionMs: positionMs)
    }

    /// Follows the playing track: loads its lyrics, or clears when nothing plays.
    public func show(for track: QueueTrack?) {
        guard let track else {
            task?.cancel()
            requested = nil
            state = nil
            return
        }
        let request = LyricsRequest(title: track.title, artist: track.artist)
        guard request != requested || state?.isFailed == true else { return }
        load(request)
    }

    public func retry() {
        if let requested { load(requested) }
    }

    private func load(_ request: LyricsRequest) {
        task?.cancel()
        requested = request
        let held = cache[request]
        if let hit = held, clock.now().timeIntervalSince(hit.storedAt) < Self.cacheLifetime {
            state = .loaded(hit.lyrics)
            return
        }
        state = .loading
        task = Task { await fetch(request) }
    }

    private func fetch(_ request: LyricsRequest) async {
        do throws(RequestFailure) {
            let lyrics = try await server.lyrics(for: request)
            guard requested == request else { return }
            remember(lyrics, for: request)
            state = .loaded(lyrics)
        } catch {
            guard requested == request, error != .cancelled else { return }
            state = .failed(error)
        }
    }

    private func remember(_ lyrics: Lyrics, for request: LyricsRequest) {
        let oldest = cache.min { $0.value.storedAt < $1.value.storedAt }?.key
        if cache.count >= Self.maxCached, let oldest { cache[oldest] = nil }
        cache[request] = (lyrics, clock.now())
    }
}

extension Load {
    fileprivate var isLoading: Bool {
        if case .loading = self { return true }
        return false
    }

    fileprivate var isFailed: Bool {
        if case .failed = self { return true }
        return false
    }
}
