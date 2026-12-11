@MainActor
public final class SerialWork {
    private var tail: Task<Void, Never>?

    public init() {}

    public func enqueue(_ work: @escaping @Sendable () async -> Void) {
        let previous = tail
        tail = Task {
            await previous?.value
            await work()
        }
    }

    public func idle() async {
        await tail?.value
    }
}
