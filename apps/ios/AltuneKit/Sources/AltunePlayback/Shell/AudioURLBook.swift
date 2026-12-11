import AltuneShared
import Foundation

/// Holds presigned audio urls so a track starts without waiting for the server: urls for the
/// tracks on screen (`warm`) and for the next track are asked for early, one batch at a time,
/// and refreshed five minutes before they expire. A track asked for twice while a request is out
/// shares it.
@MainActor
public final class AudioURLBook {
    public struct Resolved: Equatable, Sendable {
        public let url: URL
        public let expiresAt: Date
        /// True when the url was already held or on its way, so the person did not wait for it.
        public let prefetched: Bool
        public let version: String?
    }

    static let maxPerRequest = 25
    static let maxHeld = 200
    static let minRefreshMs = 30_000

    private struct Inflight {
        let token: Int
        let task: Task<Result<AudioURL, RequestFailure>, Never>
    }

    private let server: any AudioURLServer
    private let clock: any WallClock
    private let timers: any Timers
    private var held: [String: AudioURL] = [:]
    private var heldOrder: [String] = []
    private var inflight: [String: Inflight] = [:]
    private var wanted: [String] = []
    private var cancelRefresh: (@MainActor () -> Void)?
    private var generation = 0
    private var nextToken = 0
    public private(set) var allowsPrefetch = true

    public init(server: any AudioURLServer, clock: any WallClock, timers: any Timers) {
        self.server = server
        self.clock = clock
        self.timers = timers
    }

    public func take(_ trackID: String) async throws(RequestFailure) -> Resolved {
        if let ready = freshEntry(trackID) {
            return Self.resolved(ready, prefetched: true)
        }
        if let started = inflight[trackID] {
            return Self.resolved(try await started.task.value.get(), prefetched: true)
        }
        request([trackID])
        guard let requested = inflight[trackID] else { throw RequestFailure.unreadableReply }
        return Self.resolved(try await requested.task.value.get(), prefetched: false)
    }

    private static func resolved(_ entry: AudioURL, prefetched: Bool) -> Resolved {
        Resolved(
            url: entry.url, expiresAt: entry.expiresAt, prefetched: prefetched,
            version: entry.version)
    }

    /// Asks early for the urls of tracks the person is likely to play. Failures are not shown:
    /// `take` asks again when the track is played.
    public func warm(_ trackIDs: [String]) {
        wanted = Array(trackIDs.prefix(Self.maxPerRequest))
        fetchMissing(wanted)
        scheduleRefresh()
    }

    /// Drops a url that did not play, so the next `take` asks for a new one.
    public func forget(_ trackID: String) {
        held[trackID] = nil
        heldOrder.removeAll { $0 == trackID }
    }

    /// Forgets everything and ignores answers still on their way: they belong to the last user.
    public func clear() {
        generation += 1
        held = [:]
        heldOrder = []
        inflight = [:]
        wanted = []
        stopRefresh()
        allowsPrefetch = true
    }

    private func freshEntry(_ trackID: String) -> AudioURL? {
        guard let entry = held[trackID],
            AudioURLRules.isUsable(expiresAt: entry.expiresAt, now: clock.now())
        else { return nil }
        return entry
    }

    private func fetchMissing(_ trackIDs: [String]) {
        let missing = trackIDs.filter { freshEntry($0) == nil && inflight[$0] == nil }
        if !missing.isEmpty { request(Array(missing.prefix(Self.maxPerRequest))) }
    }

    private func request(_ trackIDs: [String]) {
        let owned = generation
        let server = server
        let batch = Task { () async -> Result<AudioURLBatch, RequestFailure> in
            do throws(RequestFailure) {
                return .success(try await server.resolve(trackIDs))
            } catch {
                return .failure(error)
            }
        }
        for trackID in trackIDs {
            nextToken += 1
            let token = nextToken
            let task = Task { [weak self] () async -> Result<AudioURL, RequestFailure> in
                let outcome = await self?.finish(trackID, batch: batch, owned: owned, token: token)
                return outcome ?? .failure(.cancelled)
            }
            inflight[trackID] = Inflight(token: token, task: task)
        }
    }

    private func finish(
        _ trackID: String,
        batch: Task<Result<AudioURLBatch, RequestFailure>, Never>,
        owned: Int,
        token: Int
    ) async -> Result<AudioURL, RequestFailure> {
        let outcome: Result<AudioURL, RequestFailure>
        do throws(RequestFailure) {
            let reply = try await batch.value.get()
            outcome = .success(try accept(reply, for: trackID, owned: owned))
        } catch {
            outcome = .failure(error)
        }
        settle(trackID, token: token)
        return outcome
    }

    private func accept(
        _ reply: AudioURLBatch,
        for trackID: String,
        owned: Int
    ) throws(RequestFailure) -> AudioURL {
        guard owned == generation else { throw RequestFailure.cancelled }
        allowsPrefetch = reply.prefetchEnabled
        guard let match = reply.urls.first(where: { $0.trackID == trackID }) else {
            throw RequestFailure.refused(.notFound)
        }
        remember(match)
        return match
    }

    private func remember(_ entry: AudioURL) {
        forget(entry.trackID)
        held[entry.trackID] = entry
        heldOrder.append(entry.trackID)
        let now = clock.now()
        while let oldest = heldOrder.first, let oldestEntry = held[oldest] {
            let usable = AudioURLRules.isUsable(expiresAt: oldestEntry.expiresAt, now: now)
            if heldOrder.count <= Self.maxHeld, usable { break }
            forget(oldest)
        }
    }

    private func settle(_ trackID: String, token: Int) {
        if inflight[trackID]?.token == token { inflight[trackID] = nil }
        scheduleRefresh()
    }

    private func scheduleRefresh() {
        stopRefresh()
        let expiries = wanted.compactMap { held[$0]?.expiresAt }
        guard let delay = AudioURLRules.refreshDelay(expiries: expiries, now: clock.now()) else {
            return
        }
        let milliseconds = max(Int(delay * 1_000), Self.minRefreshMs)
        cancelRefresh = timers.after(milliseconds: milliseconds) { [weak self] in
            guard let self else { return }
            fetchMissing(wanted)
        }
    }

    private func stopRefresh() {
        cancelRefresh?()
        cancelRefresh = nil
    }
}
