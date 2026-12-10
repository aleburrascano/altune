import AltuneShared
import AltuneTelemetry
import AltuneTestSupport
import Foundation

/// Takes every event unless a test says otherwise, and records each one it was asked to send.
public actor FakeEventSender: EventSender {
    public typealias Reply = @Sendable (WireEvent) async -> Result<Void, RequestFailure>

    public let log = CallLog<WireEvent>()
    private var reply: Reply = { _ in .success(()) }

    public init() {}

    public func onSend(_ reply: @escaping Reply) {
        self.reply = reply
    }

    public func send(_ event: WireEvent) async throws(RequestFailure) {
        await log.record(event)
        try await reply(event).get()
    }
}

/// The in-memory outbox store: the same contract as the file store (`OutboxStoreContract`).
public actor InMemoryOutboxStore: OutboxStore {
    private var held: [OutboxEntry]
    private var loadFailure: OutboxStoreError?
    private var saveFailure: OutboxStoreError?
    public private(set) var saveCount = 0

    public init(holding entries: [OutboxEntry] = []) {
        held = entries
    }

    public func load() async throws(OutboxStoreError) -> [OutboxEntry] {
        if let loadFailure { throw loadFailure }
        return held
    }

    public func save(_ entries: [OutboxEntry]) async throws(OutboxStoreError) {
        if let saveFailure { throw saveFailure }
        held = entries
        saveCount += 1
    }

    public func failLoads(with error: OutboxStoreError?) {
        loadFailure = error
    }

    public func failSaves(with error: OutboxStoreError?) {
        saveFailure = error
    }

    public var entries: [OutboxEntry] { held }
}

/// Ids `id-1`, `id-2`, ... and a `random` a test sets.
public final class SequentialEntropy: TelemetryEntropy, @unchecked Sendable {
    private let lock = NSLock()
    private var next = 0
    private var value: Double

    public init(random: Double = 0) {
        value = random
    }

    public func setRandom(_ random: Double) {
        lock.withLock { value = random }
    }

    public func random() -> Double {
        lock.withLock { value }
    }

    public func newID() -> String {
        lock.withLock {
            next += 1
            return "id-\(next)"
        }
    }
}

public final class RecordingLog: TelemetryLog, @unchecked Sendable {
    private let lock = NSLock()
    private var lines: [String] = []

    public init() {}

    public var warnings: [String] { lock.withLock { lines } }

    public func warn(_ message: String) {
        lock.withLock { lines.append(message) }
    }
}
