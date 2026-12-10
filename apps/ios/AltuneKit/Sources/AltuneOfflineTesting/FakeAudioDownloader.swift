import AltuneOffline
import AltuneTestSupport
import Foundation

/// An `AudioDownloader` a test steers. By default every url downloads the bytes `audio`. Queue
/// answers for one url with `script`; a `hold` answer waits until the test calls `release(url)`,
/// and ends with `cancelled` if the task is cancelled first, so a test never hangs on it.
public final class FakeAudioDownloader: AudioDownloader, @unchecked Sendable {
    public enum Answer: Sendable {
        case succeed(Data)
        case fail(DownloadFailure)
        case hold
    }

    public let log = CallLog<URL>()
    public let concurrency = Concurrency()

    private struct Waiter {
        let url: URL
        let continuation: CheckedContinuation<Bool, Never>
    }

    private let lock = NSLock()
    private var scripts: [URL: [Answer]] = [:]
    private var waiters: [UUID: Waiter] = [:]
    private var cancelledEarly: Set<UUID> = []
    private var released: Set<URL> = []

    public static let audio = Data("fake audio".utf8)

    public init() {}

    public func script(_ url: URL, _ answers: [Answer]) {
        lock.withLock { scripts[url] = answers }
    }

    /// Lets every download of `url` that is held, and every later one, go on.
    public func release(_ url: URL) {
        let ready: [Waiter] = lock.withLock {
            released.insert(url)
            let ids = waiters.filter { $0.value.url == url }.map(\.key)
            return ids.compactMap { waiters.removeValue(forKey: $0) }
        }
        for waiter in ready { waiter.continuation.resume(returning: true) }
    }

    public func fetch(
        _ url: URL,
        into store: any FileStore,
        directory: String,
        name: String,
        timeoutSeconds: Double
    ) async throws(DownloadFailure) {
        await log.record(url)
        await concurrency.enter()
        let answer = nextAnswer(for: url)
        let outcome: Result<Data, DownloadFailure> = await settle(answer, url: url)
        await concurrency.leave()
        let data = try outcome.get()
        do {
            try store.write(data, directory, name)
        } catch {
            throw DownloadFailure(error)
        }
    }

    private func nextAnswer(for url: URL) -> Answer {
        lock.withLock {
            guard var queued = scripts[url], !queued.isEmpty else { return .succeed(Self.audio) }
            let first = queued.removeFirst()
            scripts[url] = queued
            return first
        }
    }

    private func settle(_ answer: Answer, url: URL) async -> Result<Data, DownloadFailure> {
        if Task.isCancelled { return .failure(.cancelled) }
        switch answer {
        case .succeed(let data):
            return .success(data)
        case .fail(let failure):
            return .failure(failure)
        case .hold:
            return await hold(url) ? .success(Self.audio) : .failure(.cancelled)
        }
    }

    private func hold(_ url: URL) async -> Bool {
        let id = UUID()
        return await withTaskCancellationHandler {
            await withCheckedContinuation { continuation in
                let outcome: Bool? = lock.withLock {
                    if cancelledEarly.remove(id) != nil { return false }
                    if released.contains(url) { return true }
                    waiters[id] = Waiter(url: url, continuation: continuation)
                    return nil
                }
                if let outcome { continuation.resume(returning: outcome) }
            }
        } onCancel: {
            let waiter: Waiter? = lock.withLock {
                guard let waiter = waiters.removeValue(forKey: id) else {
                    cancelledEarly.insert(id)
                    return nil
                }
                return waiter
            }
            waiter?.continuation.resume(returning: false)
        }
    }
}
