public enum OutboxPersistence {
    public static let windowMs = 1_000

    public static func writeAllowed(lastWriteMs: Int?, nowMs: Int, windowMs: Int) -> Bool {
        guard let lastWriteMs else { return true }
        return nowMs - lastWriteMs >= windowMs || nowMs < lastWriteMs
    }
}
