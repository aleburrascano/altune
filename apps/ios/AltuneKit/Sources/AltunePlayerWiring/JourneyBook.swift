@MainActor
public final class JourneyBook<Held> {
    public static var capacity: Int { 64 }

    private var held: [String: Held] = [:]
    private var order: [String] = []

    public init() {}

    public var count: Int {
        held.count
    }

    public func contains(_ key: String) -> Bool {
        held[key] != nil
    }

    public func hold(_ value: Held, key: String) {
        if held.removeValue(forKey: key) != nil {
            order.removeAll { $0 == key }
        }
        held[key] = value
        order.append(key)
        while held.count > Self.capacity, let oldest = order.first {
            order.removeFirst()
            held.removeValue(forKey: oldest)
        }
    }

    public func take(_ key: String) -> Held? {
        guard let value = held.removeValue(forKey: key) else { return nil }
        order.removeAll { $0 == key }
        return value
    }

    public func clear() {
        held = [:]
        order = []
    }
}
