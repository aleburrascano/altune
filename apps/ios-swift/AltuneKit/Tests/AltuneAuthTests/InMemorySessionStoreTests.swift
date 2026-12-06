import AltuneAuthTesting
import Testing

struct InMemorySessionStoreTests {
    @Test("the in-memory store keeps the SessionStore contract the Keychain store must keep")
    func keepsTheContract() async throws {
        try await SessionStoreContract.verify { InMemorySessionStore() }
    }
}
