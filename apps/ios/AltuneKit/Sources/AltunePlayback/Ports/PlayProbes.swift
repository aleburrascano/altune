public struct PlayProbes: Sendable {
    public let launchedAtMs: Int
    public let isSessionRenewing: @Sendable @MainActor () -> Bool

    public init(launchedAtMs: Int, isSessionRenewing: @escaping @Sendable @MainActor () -> Bool) {
        self.launchedAtMs = launchedAtMs
        self.isSessionRenewing = isSessionRenewing
    }
}
