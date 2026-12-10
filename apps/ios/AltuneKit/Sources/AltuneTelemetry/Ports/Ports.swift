import AltuneShared
import Foundation

/// Sends one event to the server. It asks for the access token itself when it sends, so no
/// token ever sits in the outbox. A failure says what to do with the event (`SendRetry`).
public protocol EventSender: Sendable {
    func send(_ event: WireEvent) async throws(RequestFailure)
}

public struct OutboxStoreError: Error, Equatable, Sendable {
    public let reason: String

    public init(reason: String) {
        self.reason = reason
    }
}

/// Keeps the outbox between launches. A store that has never been saved loads as empty, and one
/// that holds unreadable data keeps only the entries it can read. Saving replaces everything.
public protocol OutboxStore: Sendable {
    func load() async throws(OutboxStoreError) -> [OutboxEntry]
    func save(_ entries: [OutboxEntry]) async throws(OutboxStoreError)
}

/// Where ids and luck come from, so a test can make them the same every time.
public protocol TelemetryEntropy: Sendable {
    /// A number from 0 up to, not including, 1.
    func random() -> Double
    func newID() -> String
}

public struct SystemEntropy: TelemetryEntropy {
    public init() {}

    public func random() -> Double {
        Double.random(in: 0..<1)
    }

    public func newID() -> String {
        UUID().uuidString.lowercased()
    }
}

/// Telemetry never throws into the app: what it cannot do it says here and carries on.
public protocol TelemetryLog: Sendable {
    func warn(_ message: String)
}
