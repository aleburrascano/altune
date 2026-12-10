import AltuneAuth
import Foundation

struct KeychainSessionStore: SessionStore {
    static let defaultService = "com.altune.app.native.session"

    private let item: KeychainItem

    init(service: String = KeychainSessionStore.defaultService) {
        item = KeychainItem(service: service, account: "session", noun: "session")
    }

    func load() async throws(SessionStoreError) -> Session? {
        guard let data = try item.read() else { return nil }
        guard let session = try? Session(decoding: data) else { throw .unreadable }
        return session
    }

    func save(_ session: Session) async throws(SessionStoreError) {
        let data: Data
        do {
            data = try session.encoded()
        } catch {
            throw .unavailable(message: "the session could not be encoded: \(error)")
        }
        try item.write(data)
    }

    func clear() async throws(SessionStoreError) {
        try item.delete()
    }
}
