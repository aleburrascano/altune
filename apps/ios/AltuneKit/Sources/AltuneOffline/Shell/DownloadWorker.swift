import AltuneShared
import Foundation

/// What the worker needs to ask of whoever owns the pins.
@MainActor
protocol DownloadWorkerDelegate: AnyObject {
    /// False once the person unpinned the track (or it was wiped): the worker stops its work.
    func isStillDownloading(_ trackID: String) -> Bool
    /// Marks the track as downloading. False when it is no longer waiting, so it is skipped.
    func downloadStarted(_ trackID: String) -> Bool
    func downloadSettled(_ trackID: String, outcome: Result<FinishedDownload, AttemptFailure>)
    func attemptFailed(_ trackID: String, failure: AttemptFailure, willRetry: Bool)
}

struct FinishedDownload: Equatable, Sendable {
    let file: String
    let version: String?
    let bytes: Int64
}

/// Downloads the queued tracks, at most `maxConcurrentDownloads` at a time. A try that fails
/// for a reason a later try can cure is repeated after a growing, jittered wait, up to
/// `maxAttempts` tries. Each try asks for a signed url, downloads to `<name>.tmp`, and renames
/// the file only when it is whole, so a half file is never taken for a track.
@MainActor
final class DownloadWorker {
    private let limits: OfflineLimits
    private let urls: any PinnedAudioURLs
    private let downloader: any AudioDownloader
    private let files: PinnedFiles
    private let clock: any WallClock
    private let random: @Sendable () -> Double
    weak var delegate: (any DownloadWorkerDelegate)?

    private var queue: [String] = []
    private var running: [String: Task<Void, Never>] = [:]

    init(
        limits: OfflineLimits,
        urls: any PinnedAudioURLs,
        downloader: any AudioDownloader,
        files: PinnedFiles,
        clock: any WallClock,
        random: @escaping @Sendable () -> Double
    ) {
        self.limits = limits
        self.urls = urls
        self.downloader = downloader
        self.files = files
        self.clock = clock
        self.random = random
    }

    var isIdle: Bool {
        queue.isEmpty && running.isEmpty
    }

    func enqueue(_ trackIDs: [String]) {
        for id in trackIDs where !queue.contains(id) {
            queue.append(id)
        }
        pump()
    }

    /// True while the track is waiting or being downloaded.
    func handles(_ trackID: String) -> Bool {
        queue.contains(trackID) || running[trackID] != nil
    }

    /// Forgets a track: out of the queue, and its running download cancelled.
    func cancel(_ trackID: String) {
        queue.removeAll { $0 == trackID }
        running[trackID]?.cancel()
    }

    /// Cancels everything and returns when every download has ended.
    func stopAll() async {
        queue = []
        let tasks = Array(running.values)
        for task in tasks { task.cancel() }
        for task in tasks { await task.value }
    }

    /// Returns when the queue is empty and nothing runs.
    func untilIdle() async {
        while let task = running.values.first {
            await task.value
        }
    }

    private func pump() {
        while running.count < limits.maxConcurrentDownloads {
            guard let next = queue.firstIndex(where: { running[$0] == nil }) else { return }
            let id = queue.remove(at: next)
            guard delegate?.downloadStarted(id) == true else { continue }
            running[id] = Task { [self] in
                await run(id)
                running[id] = nil
                pump()
            }
        }
    }

    private func run(_ trackID: String) async {
        let outcome = await tries(trackID)
        let wanted = !Task.isCancelled && delegate?.isStillDownloading(trackID) == true
        guard wanted else {
            if case .success(let done) = outcome { files.delete(done.file) }
            return
        }
        delegate?.downloadSettled(trackID, outcome: outcome)
    }

    private func tries(_ trackID: String) async -> Result<FinishedDownload, AttemptFailure> {
        var attempt = 1
        while true {
            let outcome = await tryOnce(trackID)
            guard case .failure(let failure) = outcome, failure != .cancelled else {
                return outcome
            }
            let mayRetry =
                failure.isRetryable && attempt < limits.maxAttempts
                && !Task.isCancelled && delegate?.isStillDownloading(trackID) == true
            delegate?.attemptFailed(trackID, failure: failure, willRetry: mayRetry)
            guard mayRetry else { return outcome }
            if failure == .expiredLink { urls.forget(trackID: trackID) }
            guard await wait(beforeRetry: attempt) else { return .failure(.cancelled) }
            attempt += 1
        }
    }

    private func wait(beforeRetry retry: Int) async -> Bool {
        let milliseconds = RetrySchedule.delayMs(
            retry: retry, random: random(), baseMs: limits.retryBaseMs)
        do {
            try await clock.sleep(
                until: clock.now().addingTimeInterval(Double(milliseconds) / 1_000))
        } catch {
            return false
        }
        return !Task.isCancelled
    }

    private func tryOnce(_ trackID: String) async -> Result<FinishedDownload, AttemptFailure> {
        if files.isFull(limits) { return .failure(.storageFull) }
        let link: PinnedAudioLink
        do throws(RequestFailure) {
            link = try await urls.link(for: trackID)
        } catch {
            return .failure(AttemptFailure(error))
        }
        guard let name = PinnedNames.fileName(trackID: trackID, url: link.url.absoluteString)
        else { return .failure(.rejected) }
        return await transfer(link, as: name)
    }

    private func transfer(
        _ link: PinnedAudioLink,
        as name: String
    ) async -> Result<FinishedDownload, AttemptFailure> {
        let partial = PinnedNames.unfinishedName(name)
        do throws(DownloadFailure) {
            try await downloader.fetch(
                link.url, into: files.store, directory: PinnedFiles.directory, name: partial,
                timeoutSeconds: limits.downloadTimeoutSeconds)
        } catch {
            files.delete(partial)
            return .failure(AttemptFailure(error))
        }
        do throws(FileStoreError) {
            try files.finish(partial, as: name)
        } catch {
            files.delete(partial)
            return .failure(.disk)
        }
        let bytes = files.size(of: name) ?? 0
        return .success(FinishedDownload(file: name, version: link.version, bytes: bytes))
    }
}
