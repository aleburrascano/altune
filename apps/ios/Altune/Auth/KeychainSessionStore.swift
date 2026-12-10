import AltuneAuth
import Foundation
import Security

struct KeychainSessionStore: SessionStore {
    static let defaultService = "com.altune.app.native.session"
    private static let account = "session"

    let service: String

    init(service: String = KeychainSessionStore.defaultService) {
        self.service = service
    }

    func load() async throws(SessionStoreError) -> Session? {
        var query = identity
        query[kSecReturnData as String] = true
        query[kSecMatchLimit as String] = kSecMatchLimitOne
        var item: CFTypeRef?
        let status = SecItemCopyMatching(query as CFDictionary, &item)
        switch status {
        case errSecSuccess:
            return try decode(item)
        case errSecItemNotFound:
            return nil
        default:
            throw failure(status, doing: "read")
        }
    }

    func save(_ session: Session) async throws(SessionStoreError) {
        let data: Data
        do {
            data = try session.encoded()
        } catch {
            throw .unavailable(message: "the session could not be encoded: \(error)")
        }
        let update = [kSecValueData as String: data]
        let updated = SecItemUpdate(identity as CFDictionary, update as CFDictionary)
        switch updated {
        case errSecSuccess:
            return
        case errSecItemNotFound:
            try add(data)
        default:
            throw failure(updated, doing: "update")
        }
    }

    func clear() async throws(SessionStoreError) {
        let status = SecItemDelete(identity as CFDictionary)
        guard status == errSecSuccess || status == errSecItemNotFound else {
            throw failure(status, doing: "delete")
        }
    }

    private var identity: [String: Any] {
        [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: Self.account,
        ]
    }

    private func add(_ data: Data) throws(SessionStoreError) {
        var attributes = identity
        attributes[kSecValueData as String] = data
        attributes[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
        let status = SecItemAdd(attributes as CFDictionary, nil)
        guard status == errSecSuccess else { throw failure(status, doing: "add") }
    }

    private func decode(_ item: CFTypeRef?) throws(SessionStoreError) -> Session {
        guard let data = item as? Data, let session = try? Session(decoding: data) else {
            throw .unreadable
        }
        return session
    }

    private func failure(_ status: OSStatus, doing action: String) -> SessionStoreError {
        let reason = SecCopyErrorMessageString(status, nil) as String? ?? "status \(status)"
        return .unavailable(message: "the keychain could not \(action) the session: \(reason)")
    }
}
