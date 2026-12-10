/// Holds the PKCE verifier between the request that sent its challenge and the link that comes
/// back. One slot: a new round trip replaces the last. The app keeps it somewhere that survives
/// a relaunch, since an email link can arrive hours later.
public protocol VerifierStore: Sendable {
    func load() async throws(SessionStoreError) -> String?
    func save(_ verifier: String) async throws(SessionStoreError)
    func clear() async throws(SessionStoreError)
}

/// Keeps the verifier only while the app runs. A link opened after a relaunch is refused.
public actor MemoryVerifierStore: VerifierStore {
    private var held: String?

    public init() {}

    public func load() async throws(SessionStoreError) -> String? { held }

    public func save(_ verifier: String) async throws(SessionStoreError) { held = verifier }

    public func clear() async throws(SessionStoreError) { held = nil }
}
