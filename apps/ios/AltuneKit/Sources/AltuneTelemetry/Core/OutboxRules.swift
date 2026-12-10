/// An event waiting to be sent and the signed-in user who made it (`nil` before anyone was known).
/// It holds no token: the sender asks for one when it sends.
public struct OutboxEntry: Codable, Equatable, Sendable {
    public let event: WireEvent
    public let owner: String?

    public init(event: WireEvent, owner: String?) {
        self.event = event
        self.owner = owner
    }
}

/// The limits, held to `packages/test-cases/telemetry/outbox.json`.
public enum OutboxLimits {
    public static let maxEntries = 50
    public static let maxDiagnosticEntries = 20
    public static let batchSize = 5
    public static let flushDelayMs = 1_000
}

public enum OutboxRules {
    private static let diagnosticTypes: Set<EventType> = [.downloadUI, .clientError]

    private static func isDiagnostic(_ entry: OutboxEntry) -> Bool {
        diagnosticTypes.contains(entry.event.type)
    }

    /// Keeps the newest `max` entries. Diagnostic entries give way to the others and are held to
    /// `maxDiagnostic` and to the room the others leave. Order is kept.
    public static func cap(
        _ entries: [OutboxEntry],
        max: Int,
        maxDiagnostic: Int
    ) -> [OutboxEntry] {
        let labels = newest(entries.filter { !isDiagnostic($0) }, max)
        let room = Swift.max(0, Swift.min(maxDiagnostic, max - labels.count))
        let diagnostics = newest(entries.filter(isDiagnostic), room)
        let kept = Set((labels + diagnostics).map(\.event.eventID))
        return entries.filter { kept.contains($0.event.eventID) }
    }

    /// One entry per id: a later one replaces an earlier one in the earlier place.
    public static func dedupeByID(_ entries: [OutboxEntry]) -> [OutboxEntry] {
        var order: [String] = []
        var byID: [String: OutboxEntry] = [:]
        for entry in entries {
            let id = entry.event.eventID
            if byID.updateValue(entry, forKey: id) == nil { order.append(id) }
        }
        return order.compactMap { byID[$0] }
    }

    /// The oldest entries not yet tried in this pass.
    public static func nextBatch(
        _ queue: [OutboxEntry],
        attempted: Set<String>,
        size: Int
    ) -> [OutboxEntry] {
        Array(queue.filter { !attempted.contains($0.event.eventID) }.prefix(size))
    }

    public static func isOwned(_ entry: OutboxEntry, by owner: String?) -> Bool {
        entry.owner == owner
    }

    /// A known user keeps only their own entries; before anyone is known nothing is dropped.
    public static func keep(_ entries: [OutboxEntry], for owner: String?) -> [OutboxEntry] {
        guard let owner else { return entries }
        return entries.filter { $0.owner == owner }
    }

    private static func newest(_ entries: [OutboxEntry], _ max: Int) -> [OutboxEntry] {
        entries.count <= max ? entries : Array(entries.suffix(max))
    }
}
