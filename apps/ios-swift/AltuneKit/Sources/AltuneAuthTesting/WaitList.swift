import Foundation

public struct WaitTimedOut: Error, CustomStringConvertible {
    public let what: String
    public let timeout: Duration

    public init(what: String, timeout: Duration) {
        self.what = what
        self.timeout = timeout
    }

    public var description: String {
        "gave up waiting for \(what) after \(timeout); the code under test never got there"
    }
}

final class WaitList: @unchecked Sendable {
    static let defaultTimeout = Duration.seconds(5)

    private struct Entry {
        let threshold: Int
        let continuation: CheckedContinuation<Void, any Error>
    }

    private let lock = NSLock()
    private var entries: [UUID: Entry] = [:]
    private var failedBeforeAdded: [UUID: any Error] = [:]

    func add(_ id: UUID, threshold: Int, _ continuation: CheckedContinuation<Void, any Error>) {
        let early: (any Error)? = lock.withLock {
            if let error = failedBeforeAdded.removeValue(forKey: id) { return error }
            entries[id] = Entry(threshold: threshold, continuation: continuation)
            return nil
        }
        if let early { continuation.resume(throwing: early) }
    }

    func release(upTo count: Int) {
        let ready: [Entry] = lock.withLock {
            let ids = entries.filter { $0.value.threshold <= count }.map(\.key)
            return ids.compactMap { entries.removeValue(forKey: $0) }
        }
        for entry in ready {
            entry.continuation.resume()
        }
    }

    func fail(_ id: UUID, with error: any Error) {
        let entry: Entry? = lock.withLock {
            guard let entry = entries.removeValue(forKey: id) else {
                failedBeforeAdded[id] = error
                return nil
            }
            return entry
        }
        entry?.continuation.resume(throwing: error)
    }

    func watchdog(_ id: UUID, what: String, timeout: Duration) -> Task<Void, Never> {
        Task { [self] in
            guard (try? await Task.sleep(for: timeout)) != nil else { return }
            fail(id, with: WaitTimedOut(what: what, timeout: timeout))
        }
    }
}
