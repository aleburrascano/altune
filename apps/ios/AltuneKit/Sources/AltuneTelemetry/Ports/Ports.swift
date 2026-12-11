import AltuneShared
import Foundation

public protocol EventSender: Sendable {
    func send(_ event: WireEvent, open: Bool) async throws(SendFailure)
}

public struct OutboxStoreError: Error, Equatable, Sendable {
    public let reason: String

    public init(reason: String) {
        self.reason = reason
    }
}

public protocol OutboxStore: Sendable {
    func load() async throws(OutboxStoreError) -> [OutboxEntry]
    func save(_ entries: [OutboxEntry]) async throws(OutboxStoreError)
}

public protocol TelemetryEntropy: Sendable {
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

public protocol TelemetryLog: Sendable {
    func warn(_ message: String)
}
