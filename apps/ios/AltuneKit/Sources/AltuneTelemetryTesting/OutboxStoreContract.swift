import AltuneTelemetry

public struct OutboxStoreContractViolation: Error, CustomStringConvertible {
    public let description: String
}

/// What every `OutboxStore` keeps, run against the in-memory fake and the file store.
public enum OutboxStoreContract {
    private static func entry(_ id: String, owner: String? = nil) -> OutboxEntry {
        OutboxEntry(
            event: WireEvent(
                type: .resultsShown,
                searchID: "search-\(id)",
                correlationID: nil,
                payload: [
                    "session_id": .string("s"),
                    "results": .array([
                        .object(["position": .int(0), "provider": .null, "ok": .bool(true)])
                    ]),
                ],
                eventID: id,
                clientOccurredAt: "2026-12-10T08:00:00.000Z"
            ),
            owner: owner
        )
    }

    public static func verify(makeStore: () -> any OutboxStore) async throws {
        try await expectEmptyAtStart(makeStore())
        try await expectSavedEntriesComeBackInOrder(makeStore())
        try await expectSaveReplaces(makeStore())
        try await expectSavingNothingEmptiesIt(makeStore())
    }

    private static func expectEmptyAtStart(_ store: any OutboxStore) async throws {
        try require(try await store.load().isEmpty, "a new store holds no entries")
    }

    private static func expectSavedEntriesComeBackInOrder(_ store: any OutboxStore) async throws {
        let saved = [entry("a", owner: "u1"), entry("b"), entry("c", owner: "u2")]
        try await store.save(saved)
        try require(try await store.load() == saved, "saved entries load back unchanged, in order")
    }

    private static func expectSaveReplaces(_ store: any OutboxStore) async throws {
        try await store.save([entry("a"), entry("b")])
        try await store.save([entry("c")])
        try require(try await store.load() == [entry("c")], "saving again replaces what was held")
    }

    private static func expectSavingNothingEmptiesIt(_ store: any OutboxStore) async throws {
        try await store.save([entry("a")])
        try await store.save([])
        try require(try await store.load().isEmpty, "saving no entries leaves the store empty")
        try await store.save([])
    }

    private static func require(_ holds: Bool, _ rule: String) throws {
        guard holds else { throw OutboxStoreContractViolation(description: rule) }
    }
}
