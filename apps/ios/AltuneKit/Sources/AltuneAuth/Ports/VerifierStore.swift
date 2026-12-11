public protocol VerifierStore: Sendable {
    func load() async throws(SessionStoreError) -> String?
    func save(_ verifier: String) async throws(SessionStoreError)
    func clear() async throws(SessionStoreError)
}

public actor MemoryVerifierStore: VerifierStore {
    private var held: String?

    public init() {}

    public func load() async throws(SessionStoreError) -> String? { held }

    public func save(_ verifier: String) async throws(SessionStoreError) { held = verifier }

    public func clear() async throws(SessionStoreError) { held = nil }
}
