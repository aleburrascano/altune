import AltuneAuthTesting
import Foundation
import Testing

@testable import Altune

struct KeychainVerifierStoreTests {
    private static func uniqueService() -> String {
        "com.altune.app.native.tests.verifier.\(UUID().uuidString)"
    }

    @Test("the Keychain store keeps every promise the in-memory fake keeps")
    func keepsTheVerifierStoreContract() async throws {
        let service = Self.uniqueService()
        let cleanup = KeychainVerifierStore(service: service)

        do {
            try await VerifierStoreContract.verify { KeychainVerifierStore(service: service) }
        } catch {
            try? await cleanup.clear()
            throw error
        }
        try await cleanup.clear()
    }

    @Test("a verifier saved by one store is there for a new one, as after a relaunch")
    func survivesANewInstance() async throws {
        let service = Self.uniqueService()
        let verifier = "verifier-verifier-verifier-verifier-verifier-1234"

        try await KeychainVerifierStore(service: service).save(verifier)
        let loaded = try await KeychainVerifierStore(service: service).load()
        try await KeychainVerifierStore(service: service).clear()

        #expect(loaded == verifier)
    }

    @Test("two services keep separate verifiers")
    func servicesAreSeparate() async throws {
        let first = KeychainVerifierStore(service: Self.uniqueService())
        let second = KeychainVerifierStore(service: Self.uniqueService())

        try await first.save("only-in-the-first")

        #expect(try await second.load() == nil)
        try await first.clear()
    }
}
