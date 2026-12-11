import AltunePlayback
import AltuneShared
import Foundation
import Observation

public enum PinAdmission: Equatable, Sendable {
    case accepted
    /// Nothing is pinned while the pins reached the cap or the device is nearly full.
    case storageFull
    case notSignedIn
    case invalidTrack
}

public struct PinBatchResult: Equatable, Sendable {
    /// Tracks newly queued: those already pinned or downloading are not counted.
    public let queued: Int
    public let refused: PinAdmission?

    public init(queued: Int, refused: PinAdmission?) {
        self.queued = queued
        self.refused = refused
    }
}

public struct UnpinBatchResult: Equatable, Sendable {
    public let requested: Int
    /// Tracks still pinned because their file could not be deleted, or that were not reached.
    public let failed: Int

    public init(requested: Int, failed: Int) {
        self.requested = requested
        self.failed = failed
    }
}

public enum WipeOutcome: Equatable, Sendable {
    case allRemoved
    /// Some file could not be deleted. None of them can play: it is not in the index, and the
    /// next sign-in removes it.
    case partial
}

/// The offline downloads of the signed-in person: which tracks are pinned, the files that hold
/// them, and the plain way back to nothing when they sign out.
///
/// Call `signIn(userID:)` once the session is known and `signOut()` when it ends. The files and
/// the index belong to one person: another person signing in finds them wiped.
@MainActor
@Observable
public final class OfflineService: LocalAudioSource {
    private static let unpinChunk = 64

    public private(set) var entries: [String: PinnedEntry] = [:]
    /// Set while the last write of the index failed; the pins in memory are still right, but
    /// would be forgotten at the next launch.
    public private(set) var indexSaveFailed = false
    /// Told each time a try of a download fails, and whether another follows.
    @ObservationIgnored public var onAttemptFailed:
        (@MainActor (_ trackID: String, _ failure: AttemptFailure, _ willRetry: Bool) -> Void)?

    @ObservationIgnored private let limits: OfflineLimits
    @ObservationIgnored private let files: PinnedFiles
    @ObservationIgnored private let index: PinIndexStore
    @ObservationIgnored private let urls: any PinnedAudioURLs
    @ObservationIgnored private let worker: DownloadWorker
    @ObservationIgnored private var user: String?

    public init(
        store: any FileStore,
        urls: any PinnedAudioURLs,
        downloader: any AudioDownloader,
        clock: any WallClock,
        random: @escaping @Sendable () -> Double,
        limits: OfflineLimits = .standard
    ) {
        self.limits = limits
        self.urls = urls
        files = PinnedFiles(store: store)
        index = PinIndexStore(store: store)
        worker = DownloadWorker(
            limits: limits, urls: urls, downloader: downloader, files: files, clock: clock,
            random: random)
        worker.delegate = self
    }

    /// True when nothing is queued or downloading.
    public var isIdle: Bool {
        worker.isIdle
    }

    public var isSignedIn: Bool {
        user != nil
    }

    public func pinnedBytes() -> Int64 {
        files.totalBytes()
    }

    // MARK: Who it belongs to

    /// Takes the index and files over for this person. Anything left by someone else, or by
    /// nobody who can be named, is removed first. Then it picks up downloads that were waiting.
    public func signIn(userID: String) async {
        guard !userID.isEmpty, user != userID else { return }
        if user != nil { _ = await signOut() }
        if case .found(let found, _) = index.load(), found.owner == userID {
            entries = found.entries
        } else {
            _ = files.deleteAll()
            entries = [:]
        }
        user = userID
        reconcile()
    }

    /// Stops the downloads and removes every file and the index.
    @discardableResult
    public func signOut() async -> WipeOutcome {
        await worker.stopAll()
        urls.clear()
        let filesGone = files.deleteAll()
        let indexGone = index.remove()
        entries = [:]
        user = nil
        indexSaveFailed = false
        return filesGone && indexGone ? .allRemoved : .partial
    }

    // MARK: Pinning

    @discardableResult
    public func pin(_ trackID: String) -> PinAdmission {
        let batch = pinMany([trackID])
        if let refused = batch.refused { return refused }
        return .accepted
    }

    /// Queues the tracks that are not pinned yet (or whose download failed). Refused as a whole
    /// when storage is full.
    @discardableResult
    public func pinMany(_ trackIDs: [String]) -> PinBatchResult {
        var seen = Set<String>()
        let unique = trackIDs.filter { seen.insert($0).inserted }
        guard user != nil else { return PinBatchResult(queued: 0, refused: .notSignedIn) }
        guard unique.allSatisfy(PinnedNames.isSafeID) else {
            return PinBatchResult(queued: 0, refused: .invalidTrack)
        }
        let fresh = unique.filter { PinnedEntry.needsDownload(entries[$0]) }
        guard !fresh.isEmpty else { return PinBatchResult(queued: 0, refused: nil) }
        guard !files.isFull(limits) else {
            return PinBatchResult(queued: 0, refused: .storageFull)
        }
        for id in fresh { entries[id] = .waiting(id, .queued) }
        persist()
        worker.enqueue(fresh)
        return PinBatchResult(queued: fresh.count, refused: nil)
    }

    /// Removes a pin and its file. False when the file could not be deleted: the track stays
    /// pinned, since its file still plays.
    @discardableResult
    public func unpin(_ trackID: String) -> Bool {
        let removed = remove(trackID)
        persist()
        return removed
    }

    /// Removes many pins, a chunk at a time so the screen stays alive. Stops early when its
    /// task is cancelled; what it did not reach counts as failed.
    public func unpinMany(_ trackIDs: [String]) async -> UnpinBatchResult {
        var seen = Set<String>()
        let unique = trackIDs.filter { seen.insert($0).inserted }
        var failed = 0
        var reached = 0
        for start in stride(from: 0, to: unique.count, by: Self.unpinChunk) {
            if Task.isCancelled { break }
            let chunk = unique[start..<min(start + Self.unpinChunk, unique.count)]
            failed += chunk.filter { !remove($0) }.count
            reached += chunk.count
            persist()
            await Task.yield()
        }
        return UnpinBatchResult(requested: unique.count, failed: failed + unique.count - reached)
    }

    /// Removes every pin and file but keeps the person signed in.
    public func unpinAll() async -> WipeOutcome {
        await worker.stopAll()
        let allGone = files.deleteAll()
        entries = allGone ? [:] : entries.filter { _, entry in survives(entry) }
        persist()
        return allGone ? .allRemoved : .partial
    }

    /// The server replaced a track's audio: the kept file is old, so it is fetched again.
    public func repinIfPinned(_ trackID: String) {
        guard entries[trackID] != nil, unpin(trackID) else { return }
        pin(trackID)
    }

    /// Brings the index and the folder back in agreement: a file with no pin is removed, a pin
    /// whose file is gone is dropped, a pin whose file is whole is ready, and what was waiting
    /// or interrupted is queued again. Call it at launch and when the app comes forward.
    public func reconcile() {
        guard user != nil, let onDisk = files.list() else { return }
        var byTrack: [String: StoredFile] = [:]
        for file in onDisk {
            if PinnedNames.isUnfinished(file.name) {
                if worker.isIdle { files.delete(file.name) }
            } else if let id = PinnedNames.trackID(ofFile: file.name), entries[id] != nil {
                byTrack[id] = file
            } else {
                files.delete(file.name)
            }
        }
        entries = entries.compactMapValues { reconciled($0, file: byTrack[$0.trackID]) }
        persist()
        worker.enqueue(entries.values.filter { $0.status == .queued }.map(\.trackID).sorted())
    }

    // MARK: Playing

    public func localURL(for trackID: String) -> URL? {
        localURL(for: trackID, expectedVersion: nil)
    }

    /// The file for a ready pin. When the server's current `expectedVersion` differs from the
    /// one the file was downloaded at, the file is stale: it is fetched again and not played.
    public func localURL(for trackID: String, expectedVersion: String?) -> URL? {
        guard user != nil, let entry = entries[trackID], entry.status == .ready,
            let file = entry.file
        else { return nil }
        if VersionRule.isStale(kept: entry.version, expected: expectedVersion) {
            repinIfPinned(trackID)
            return nil
        }
        return files.location(file)
    }

    public func markUnplayable(trackID: String) {
        guard let file = entries[trackID]?.file else { return }
        files.delete(file)
        entries[trackID] = .waiting(trackID, .failed)
        persist()
    }

    /// Resolves once nothing is queued or downloading. For tests and for a background task that
    /// must know when to stop.
    public func untilIdle() async {
        await worker.untilIdle()
    }

    // MARK: Private

    private func remove(_ trackID: String) -> Bool {
        worker.cancel(trackID)
        guard let entry = entries[trackID] else { return true }
        if let file = entry.file, !files.delete(file) { return false }
        entries[trackID] = nil
        return true
    }

    private func survives(_ entry: PinnedEntry) -> Bool {
        guard entry.status == .ready, let file = entry.file else { return false }
        return files.location(file) != nil
    }

    private func reconciled(_ entry: PinnedEntry, file: StoredFile?) -> PinnedEntry? {
        if let file {
            let version = entry.status == .ready ? entry.version : nil
            return .ready(entry.trackID, file: file.name, version: version, bytes: file.size)
        }
        switch entry.status {
        case .failed: return entry
        case .ready: return nil
        case .queued, .downloading:
            return worker.handles(entry.trackID)
                ? entry : .waiting(entry.trackID, .queued)
        }
    }

    private func persist() {
        guard user != nil else { return }
        indexSaveFailed = !index.save(PinIndex(owner: user, entries: entries))
    }
}

extension OfflineService: DownloadWorkerDelegate {
    func isStillDownloading(_ trackID: String) -> Bool {
        entries[trackID]?.status == .downloading
    }

    func downloadStarted(_ trackID: String) -> Bool {
        guard entries[trackID]?.status == .queued else { return false }
        entries[trackID] = .waiting(trackID, .downloading)
        return true
    }

    func downloadSettled(_ trackID: String, outcome: Result<FinishedDownload, AttemptFailure>) {
        switch outcome {
        case .success(let done):
            entries[trackID] = .ready(
                trackID, file: done.file, version: done.version, bytes: done.bytes)
        case .failure:
            entries[trackID] = .waiting(trackID, .failed)
        }
        persist()
    }

    func attemptFailed(_ trackID: String, failure: AttemptFailure, willRetry: Bool) {
        onAttemptFailed?(trackID, failure, willRetry)
    }
}
