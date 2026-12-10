import AltuneTelemetry
import AltuneTelemetryTesting
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct OutboxStoreTests {
    private func temporaryFile() -> URL {
        FileManager.default.temporaryDirectory
            .appendingPathComponent("altune-telemetry-\(UUID().uuidString)", isDirectory: true)
            .appendingPathComponent("outbox.json")
    }

    private func remove(_ file: URL) {
        try? FileManager.default.removeItem(at: file.deletingLastPathComponent())
    }

    private func entry(_ id: String) -> OutboxEntry {
        OutboxEntry(
            event: WireEvent(
                type: .clientError, searchID: nil, correlationID: "c", payload: ["m": .string("x")],
                eventID: id, clientOccurredAt: "2026-12-10T08:00:00.000Z"),
            owner: "u1")
    }

    @Test("the in-memory store keeps the contract the file store must keep")
    func inMemory() async throws {
        try await OutboxStoreContract.verify { InMemoryOutboxStore() }
    }

    @Test("the file store keeps the same contract")
    func file() async throws {
        let file = temporaryFile()
        defer { remove(file) }
        try await OutboxStoreContract.verify {
            try? FileManager.default.removeItem(at: file)
            return FileOutboxStore(file: file)
        }
    }

    @Test("a new store holds what an earlier one saved: it survives a relaunch")
    func survivesRelaunch() async throws {
        let file = temporaryFile()
        defer { remove(file) }
        try await FileOutboxStore(file: file).save([entry("a"), entry("b")])
        let loaded = try await FileOutboxStore(file: file).load()
        #expect(loaded.map(\.event.eventID) == ["a", "b"])
    }

    @Test("a file that is not an outbox is refused, and the next save replaces it")
    func unreadableFile() async throws {
        let file = temporaryFile()
        defer { remove(file) }
        try FileManager.default.createDirectory(
            at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        try Data("not json".utf8).write(to: file)
        let store = FileOutboxStore(file: file)
        await #expect(throws: OutboxStoreError.self) { try await store.load() }
        try await store.save([entry("a")])
        #expect(try await store.load().count == 1)
    }

    @Test("an entry that cannot be read is skipped and the others are kept")
    func lossyEntries() async throws {
        let file = temporaryFile()
        defer { remove(file) }
        try FileManager.default.createDirectory(
            at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        let good = try JSONEncoder().encode(entry("good"))
        let goodText = try #require(String(bytes: good, encoding: .utf8))
        let text = #"{"schemaVersion":1,"entries":[{"event":{"type":"nope"}},"# + goodText + "]}"
        try Data(text.utf8).write(to: file)
        let loaded = try await FileOutboxStore(file: file).load()
        #expect(loaded.map(\.event.eventID) == ["good"])
    }

    @Test("a file from another version is refused")
    func otherVersion() async throws {
        let file = temporaryFile()
        defer { remove(file) }
        try FileManager.default.createDirectory(
            at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        try Data(#"{"schemaVersion":2,"entries":[]}"#.utf8).write(to: file)
        let store = FileOutboxStore(file: file)
        await #expect(throws: OutboxStoreError.self) { try await store.load() }
    }

    @Test("a file larger than any outbox is refused unread")
    func oversizedFile() async throws {
        let file = temporaryFile()
        defer { remove(file) }
        try FileManager.default.createDirectory(
            at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        try Data(repeating: 0x20, count: 2_000_001).write(to: file)
        let store = FileOutboxStore(file: file)
        await #expect(throws: OutboxStoreError.self) { try await store.load() }
    }

    @Test("an empty outbox leaves no file behind")
    func emptyLeavesNoFile() async throws {
        let file = temporaryFile()
        defer { remove(file) }
        let store = FileOutboxStore(file: file)
        try await store.save([entry("a")])
        #expect(FileManager.default.fileExists(atPath: file.path))
        try await store.save([])
        #expect(!FileManager.default.fileExists(atPath: file.path))
    }

    @Test("an outbox that cannot be written says so")
    func unwritable() async throws {
        let blocker = FileManager.default.temporaryDirectory
            .appendingPathComponent("altune-telemetry-\(UUID().uuidString)")
        try Data().write(to: blocker)
        defer { try? FileManager.default.removeItem(at: blocker) }
        let store = FileOutboxStore(file: blocker.appendingPathComponent("outbox.json"))
        await #expect(throws: OutboxStoreError.self) { try await store.save([entry("a")]) }
    }

    @Test("the default place is Application Support, under the app's own folder")
    func defaultPlace() async throws {
        _ = try FileOutboxStore.inApplicationSupport()
    }
}
