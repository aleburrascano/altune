import AltuneAuth

/// A `VerifierStore` for tests that can fail on demand and show what it holds.
public actor InMemoryVerifierStore: VerifierStore {
    private var held: String?
    private var saveFailure: SessionStoreError?

    public init(holding verifier: String? = nil) {
        held = verifier
    }

    public var verifier: String? { held }

    public func load() async throws(SessionStoreError) -> String? { held }

    public func save(_ verifier: String) async throws(SessionStoreError) {
        if let saveFailure { throw saveFailure }
        held = verifier
    }

    public func clear() async throws(SessionStoreError) { held = nil }

    public func failSaves(with error: SessionStoreError?) {
        saveFailure = error
    }
}
