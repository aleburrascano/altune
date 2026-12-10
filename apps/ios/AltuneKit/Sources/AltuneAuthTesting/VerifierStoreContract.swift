import AltuneAuth

public enum VerifierStoreContract {
    private static let first = "verifier-first-verifier-first-verifier-first-1234"
    private static let second = "verifier-second-verifier-second-verifier-second-12"

    public static func verify(makeStore: () -> any VerifierStore) async throws {
        try await expectEmptyAtStart(makeStore())
        try await expectSavedVerifierComesBack(makeStore())
        try await expectSaveReplaces(makeStore())
        try await expectClearRemoves(makeStore())
        try await expectClearOnEmptyIsHarmless(makeStore())
    }

    private static func expectEmptyAtStart(_ store: any VerifierStore) async throws {
        try require(await store.load() == nil, "a new store holds no verifier")
    }

    private static func expectSavedVerifierComesBack(_ store: any VerifierStore) async throws {
        try await store.save(first)
        try require(await store.load() == first, "a saved verifier loads back unchanged")
        try await store.clear()
    }

    private static func expectSaveReplaces(_ store: any VerifierStore) async throws {
        try await store.save(first)
        try await store.save(second)
        try require(await store.load() == second, "saving again replaces the held verifier")
        try await store.clear()
    }

    private static func expectClearRemoves(_ store: any VerifierStore) async throws {
        try await store.save(first)
        try await store.clear()
        try require(await store.load() == nil, "a cleared store holds no verifier")
    }

    private static func expectClearOnEmptyIsHarmless(_ store: any VerifierStore) async throws {
        try await store.clear()
        try require(await store.load() == nil, "clearing an empty store leaves it empty")
    }

    private static func require(_ holds: Bool, _ rule: String) throws {
        guard holds else { throw SessionStoreContractViolation(description: rule) }
    }
}
