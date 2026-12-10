import AltuneAuth

public actor InMemorySessionStore: SessionStore {
    private var held: Session?
    private var loadFailure: SessionStoreError?
    private var saveFailure: SessionStoreError?

    public init(holding session: Session? = nil) {
        held = session
    }

    public func load() async throws(SessionStoreError) -> Session? {
        if let loadFailure { throw loadFailure }
        return held
    }

    public func save(_ session: Session) async throws(SessionStoreError) {
        if let saveFailure { throw saveFailure }
        held = session
    }

    public func clear() async throws(SessionStoreError) {
        held = nil
    }

    public func failLoads(with error: SessionStoreError?) {
        loadFailure = error
    }

    public func failSaves(with error: SessionStoreError?) {
        saveFailure = error
    }
}
