import AltuneAuth
import Foundation
import Security

struct KeychainItem: Sendable {
    let service: String
    let account: String
    let noun: String

    func read() throws(SessionStoreError) -> Data? {
        var query = identity
        query[kSecReturnData as String] = true
        query[kSecMatchLimit as String] = kSecMatchLimitOne
        var item: CFTypeRef?
        let status = SecItemCopyMatching(query as CFDictionary, &item)
        switch status {
        case errSecSuccess:
            guard let data = item as? Data else { throw .unreadable }
            return data
        case errSecItemNotFound:
            return nil
        default:
            throw failure(status, doing: "read")
        }
    }

    func write(_ data: Data) throws(SessionStoreError) {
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

    func delete() throws(SessionStoreError) {
        let status = SecItemDelete(identity as CFDictionary)
        guard status == errSecSuccess || status == errSecItemNotFound else {
            throw failure(status, doing: "delete")
        }
    }

    private var identity: [String: Any] {
        [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
        ]
    }

    private func add(_ data: Data) throws(SessionStoreError) {
        var attributes = identity
        attributes[kSecValueData as String] = data
        attributes[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
        let status = SecItemAdd(attributes as CFDictionary, nil)
        guard status == errSecSuccess else { throw failure(status, doing: "add") }
    }

    private func failure(_ status: OSStatus, doing action: String) -> SessionStoreError {
        let reason = SecCopyErrorMessageString(status, nil) as String? ?? "status \(status)"
        return .unavailable(message: "the keychain could not \(action) the \(noun): \(reason)")
    }
}
