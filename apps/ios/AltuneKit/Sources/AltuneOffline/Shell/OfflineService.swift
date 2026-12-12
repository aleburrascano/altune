import AltunePlayback
import AltuneShared
import Foundation
import Observation

public enum PinAdmission: Equatable, Sendable {
    case accepted
    case storageFull
    case notSignedIn
    case invalidTrack
}

public struct PinBatchResult: Equatable, Sendable {
    public let queued: Int
    public let queuedIDs: [String]
    public let refused: PinAdmission?

    public init(queued: Int, refused: PinAdmission?, queuedIDs: [String] = []) {
        self.queued = queued
        self.queuedIDs = queuedIDs
        self.refused = refused
    }
}

public struct SaveSettlement: Equatable, Sendable {
    public let trackID: String
    public let attempts: Int
    public let failure: AttemptFailure?
    public let bytes: Int64

    public var ready: Bool { failure == nil }

    public init(trackID: String, attempts: Int, failure: AttemptFailure?, bytes: Int64) {
        self.trackID = trackID
        self.attempts = attempts
        self.failure = failure
        self.bytes = bytes
    }
}

public enum VerifyFailure: Equatable, Sendable {
    case fileMissing
    case sizeMismatch
}

public struct VerifyReport: Equatable, Sendable {
    public let checked: Int
    public let failure: VerifyFailure?

    public var intact: Bool { failure == nil }

    public init(checked: Int, failure: VerifyFailure?) {
        self.checked = checked
        self.failure = failure
    }
}

public struct UnpinBatchResult: Equatable, Sendable {
    public let requested: Int
    public let failed: Int

    public init(requested: Int, failed: Int) {
        self.requested = requested
        self.failed = failed
    }
}

public enum WipeOutcome: Equatable, Sendable {
    case allRemoved
    case partial
}

@MainActor
@Observable
public final class OfflineService: LocalAudioSource {
    private static let unpinChunk = 64

    public private(set) var entries: [String: PinnedEntry] = [:]
    public private(set) var indexSaveFailed = false
    public private(set) var verification: SavedVerification?
    public private(set) var indexLoadMs: Int?
    @ObservationIgnored public var onAttemptFailed:
        (@MainActor (_ trackID: String, _ failure: AttemptFailure, _ willRetry: Bool) -> Void)?
    @ObservationIgnored public var onSettled: (@MainActor (SaveSettlement) -> Void)?
    @ObservationIgnored public var onRemoved: (@MainActor (_ trackID: String) -> Void)?
    @ObservationIgnored private var failedAttempts: [String: Int] = [:]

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

    public var isIdle: Bool {
        worker.isIdle
    }

    public var isSignedIn: Bool {
        user != nil
    }

    public func pinnedBytes() -> Int64 {
        files.totalBytes()
    }

    public func signIn(userID: String) async {
        guard !userID.isEmpty, user != userID else { return }
        if user != nil { _ = await signOut() }
        let loadStarted = ContinuousClock.now
        let loaded = index.load()
        indexLoadMs = Self.milliseconds(since: loadStarted)
        if case .found(let found, _) = loaded, found.owner == userID {
            entries = found.entries
        } else {
            _ = files.deleteAll()
            entries = [:]
        }
        user = userID
        reconcile()
    }

    @discardableResult
    public func signOut() async -> WipeOutcome {
        await worker.stopAll()
        urls.clear()
        let filesGone = files.deleteAll()
        let indexGone = index.remove()
        let removed = Array(entries.keys)
        entries = [:]
        failedAttempts = [:]
        for id in removed { onRemoved?(id) }
        user = nil
        indexSaveFailed = false
        return filesGone && indexGone ? .allRemoved : .partial
    }

    @discardableResult
    public func pin(_ trackID: String) -> PinAdmission {
        let batch = pinMany([trackID])
        if let refused = batch.refused { return refused }
        return .accepted
    }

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
        return PinBatchResult(queued: fresh.count, refused: nil, queuedIDs: fresh)
    }

    public func verify() -> VerifyReport {
        let ready = entries.values.filter { $0.status == .ready }
        guard let onDisk = files.list() else {
            return VerifyReport(checked: ready.count, failure: ready.isEmpty ? nil : .fileMissing)
        }
        let sizes = Dictionary(
            onDisk.map { ($0.name, $0.size) }, uniquingKeysWith: { first, _ in first })
        var failure: VerifyFailure?
        for entry in ready {
            guard let file = entry.file, let size = sizes[file] else {
                failure = .fileMissing
                break
            }
            if size != entry.bytes { failure = .sizeMismatch }
        }
        return VerifyReport(checked: ready.count, failure: failure)
    }

    public func freeBytes() -> Int64? {
        files.store.freeBytes()
    }

    @discardableResult
    public func unpin(_ trackID: String) -> Bool {
        let removed = remove(trackID)
        persist()
        return removed
    }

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

    public func unpinAll() async -> WipeOutcome {
        await worker.stopAll()
        let allGone = files.deleteAll()
        let before = Set(entries.keys)
        entries = allGone ? [:] : entries.filter { _, entry in survives(entry) }
        for id in before.subtracting(entries.keys) { onRemoved?(id) }
        persist()
        return allGone ? .allRemoved : .partial
    }

    public func repinIfPinned(_ trackID: String) {
        guard entries[trackID] != nil, unpin(trackID) else { return }
        urls.forget(trackID: trackID)
        pin(trackID)
    }

    public func reconcile() {
        let started = ContinuousClock.now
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
        verification = SavedVerification.of(
            entries: Array(entries.values), onDisk: byTrack,
            fileCheckMs: Self.milliseconds(since: started))
        entries = entries.compactMapValues { reconciled($0, file: byTrack[$0.trackID]) }
        persist()
        worker.enqueue(entries.values.filter { $0.status == .queued }.map(\.trackID).sorted())
    }

    public func localURL(for trackID: String) -> URL? {
        localURL(for: trackID, expectedVersion: nil)
    }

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

    public func untilIdle() async {
        await worker.untilIdle()
    }

    private func remove(_ trackID: String) -> Bool {
        worker.cancel(trackID)
        guard let entry = entries[trackID] else { return true }
        if let file = entry.file, !files.delete(file) { return false }
        entries[trackID] = nil
        failedAttempts[trackID] = nil
        onRemoved?(trackID)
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

    private static func milliseconds(since start: ContinuousClock.Instant) -> Int {
        let elapsed = start.duration(to: .now).components
        return Int(elapsed.seconds) * 1000 + Int(elapsed.attoseconds / 1_000_000_000_000_000)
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
        let failures = failedAttempts.removeValue(forKey: trackID) ?? 0
        switch outcome {
        case .success(let done):
            entries[trackID] = .ready(
                trackID, file: done.file, version: done.version, bytes: done.bytes)
            persist()
            onSettled?(
                SaveSettlement(
                    trackID: trackID, attempts: failures + 1, failure: nil, bytes: done.bytes))
        case .failure(let failure):
            entries[trackID] = .waiting(trackID, .failed)
            persist()
            onSettled?(
                SaveSettlement(
                    trackID: trackID, attempts: max(failures, 1), failure: failure, bytes: 0))
        }
    }

    func attemptFailed(_ trackID: String, failure: AttemptFailure, willRetry: Bool) {
        failedAttempts[trackID, default: 0] += 1
        onAttemptFailed?(trackID, failure, willRetry)
    }
}
