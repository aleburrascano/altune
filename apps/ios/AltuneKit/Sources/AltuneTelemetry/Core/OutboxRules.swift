public struct OutboxEntry: Codable, Equatable, Sendable {
    public let event: WireEvent
    public let owner: String?
    public let open: Bool

    public init(event: WireEvent, owner: String?, open: Bool = false) {
        self.event = event
        self.owner = owner
        self.open = open
    }

    public init(from decoder: any Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        event = try values.decode(WireEvent.self, forKey: .event)
        owner = try values.decodeIfPresent(String.self, forKey: .owner)
        open = try values.decodeIfPresent(Bool.self, forKey: .open) ?? false
    }
}

public enum OutboxLimits {
    public static let maxEntries = 1_000
    public static let maxDiagnosticEntries = 100
    public static let batchSize = 5
    public static let flushDelayMs = 10_000
}

public enum OutboxRules {
    private static let diagnosticTypes: Set<EventType> = [.downloadUi, .clientError]

    private static func isDiagnostic(_ entry: OutboxEntry) -> Bool {
        diagnosticTypes.contains(entry.event.type)
    }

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

    public static func dedupeByID(_ entries: [OutboxEntry]) -> [OutboxEntry] {
        var order: [String] = []
        var byID: [String: OutboxEntry] = [:]
        for entry in entries {
            let id = entry.event.eventID
            if byID.updateValue(entry, forKey: id) == nil { order.append(id) }
        }
        return order.compactMap { byID[$0] }
    }

    public static func nextBatch(
        _ queue: [OutboxEntry],
        attempted: Set<String>,
        size: Int
    ) -> [OutboxEntry] {
        Array(queue.filter { !attempted.contains($0.event.eventID) }.prefix(size))
    }

    public static func isOwned(_ entry: OutboxEntry, by owner: String?) -> Bool {
        entry.open || entry.owner == owner
    }

    public static func keep(_ entries: [OutboxEntry], for owner: String?) -> [OutboxEntry] {
        guard let owner else { return entries }
        return entries.filter { $0.open || $0.owner == owner }
    }

    public static func keepOpen(_ entries: [OutboxEntry]) -> [OutboxEntry] {
        entries.filter(\.open)
    }

    public static func isOpen(_ event: ClientEvent, signedIn: Bool) -> Bool {
        isOpen(type: event.type, payload: event.payload, signedIn: signedIn)
    }

    public static func isOpen(type: EventType, payload: Payload?, signedIn: Bool) -> Bool {
        switch type.requirement(payload: payload) {
        case .required: false
        case .anonymous: true
        case .either: !signedIn
        }
    }

    private static func newest(_ entries: [OutboxEntry], _ max: Int) -> [OutboxEntry] {
        entries.count <= max ? entries : Array(entries.suffix(max))
    }
}
