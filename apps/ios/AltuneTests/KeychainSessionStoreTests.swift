import AltuneAuth
import AltuneAuthTesting
import Foundation
import Security
import Testing

@testable import Altune

struct KeychainSessionStoreTests {
    private static func uniqueService() -> String {
        "com.altune.app.native.tests.\(UUID().uuidString)"
    }

    @Test("the Keychain store keeps every promise the in-memory fake keeps")
    func keepsTheSessionStoreContract() async throws {
        let service = Self.uniqueService()
        let cleanup = KeychainSessionStore(service: service)

        do {
            try await SessionStoreContract.verify { KeychainSessionStore(service: service) }
        } catch {
            try? await cleanup.clear()
            throw error
        }
        try await cleanup.clear()
    }

    @Test("a stored value that is not a session loads as unreadable")
    func garbageIsUnreadable() async throws {
        let service = Self.uniqueService()
        let store = KeychainSessionStore(service: service)
        let attributes: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: "session",
            kSecValueData as String: Data("not json".utf8),
        ]
        #expect(SecItemAdd(attributes as CFDictionary, nil) == errSecSuccess)

        await #expect(throws: SessionStoreError.unreadable) { try await store.load() }

        try await store.clear()
    }

    @Test("two services keep separate sessions")
    func servicesAreSeparate() async throws {
        let first = KeychainSessionStore(service: Self.uniqueService())
        let second = KeychainSessionStore(service: Self.uniqueService())
        let session = Session(
            accessToken: "a",
            refreshToken: "r",
            expiresAt: Date(timeIntervalSince1970: 1_800_000_000),
            user: AuthUser(id: "u", email: nil)
        )

        try await first.save(session)

        #expect(try await second.load() == nil)
        try await first.clear()
    }
}
