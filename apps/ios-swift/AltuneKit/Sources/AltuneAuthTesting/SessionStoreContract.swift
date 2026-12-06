import AltuneAuth
import Foundation

public struct SessionStoreContractViolation: Error, CustomStringConvertible {
    public let description: String
}

public enum SessionStoreContract {
    private static let first = Session(
        accessToken: "access-first",
        refreshToken: "refresh-first",
        expiresAt: Date(timeIntervalSince1970: 1_800_000_000),
        user: AuthUser(id: "user-first", email: "first@altune.test")
    )
    private static let second = Session(
        accessToken: "access-second",
        refreshToken: "refresh-second",
        expiresAt: Date(timeIntervalSince1970: 1_800_003_600),
        user: AuthUser(id: "user-second", email: nil)
    )

    public static func verify(makeStore: () -> any SessionStore) async throws {
        try await expectEmptyAtStart(makeStore())
        try await expectSavedSessionComesBack(makeStore())
        try await expectSaveReplaces(makeStore())
        try await expectClearRemoves(makeStore())
        try await expectClearOnEmptyIsHarmless(makeStore())
    }

    private static func expectEmptyAtStart(_ store: any SessionStore) async throws {
        try require(await store.load() == nil, "a new store holds no session")
    }

    private static func expectSavedSessionComesBack(_ store: any SessionStore) async throws {
        try await store.save(first)
        try require(await store.load() == first, "a saved session loads back unchanged")
        try await store.clear()
    }

    private static func expectSaveReplaces(_ store: any SessionStore) async throws {
        try await store.save(first)
        try await store.save(second)
        try require(await store.load() == second, "saving again replaces the held session")
        try await store.clear()
    }

    private static func expectClearRemoves(_ store: any SessionStore) async throws {
        try await store.save(first)
        try await store.clear()
        try require(await store.load() == nil, "a cleared store holds no session")
    }

    private static func expectClearOnEmptyIsHarmless(_ store: any SessionStore) async throws {
        try await store.clear()
        try require(await store.load() == nil, "clearing an empty store leaves it empty")
    }

    private static func require(_ holds: Bool, _ rule: String) throws {
        guard holds else { throw SessionStoreContractViolation(description: rule) }
    }
}
