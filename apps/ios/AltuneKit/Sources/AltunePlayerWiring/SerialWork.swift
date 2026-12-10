/// Runs async work one piece at a time, in the order it was handed over. Telemetry steps for a
/// change of who is signed in use it, so a quick sign-out then sign-in never lets the new
/// person's owner be set before the old person's events are cleared.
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

    /// Returns when everything handed over so far has finished.
    public func idle() async {
        await tail?.value
    }
}
