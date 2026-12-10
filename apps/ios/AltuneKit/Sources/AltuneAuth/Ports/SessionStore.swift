public enum SessionStoreError: Error, Equatable, Sendable {
    case unreadable
    case unavailable(message: String)
}

public protocol SessionStore: Sendable {
    func load() async throws(SessionStoreError) -> Session?
    func save(_ session: Session) async throws(SessionStoreError)
    func clear() async throws(SessionStoreError)
}
