import AltuneAuth
import AltuneAuthTesting
import Testing

struct InMemoryVerifierStoreTests {
    @Test("the test double keeps the VerifierStore contract the Keychain store must keep")
    func doubleKeepsTheContract() async throws {
        try await VerifierStoreContract.verify { InMemoryVerifierStore() }
    }

    @Test("the default memory store keeps the same contract")
    func memoryStoreKeepsTheContract() async throws {
        try await VerifierStoreContract.verify { MemoryVerifierStore() }
    }
}
