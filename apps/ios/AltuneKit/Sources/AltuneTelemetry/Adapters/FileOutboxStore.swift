import Foundation

/// Keeps the outbox in one JSON file, in Application Support by default. It holds events only:
/// no token and no password.
public actor FileOutboxStore: OutboxStore {
    /// More than the outbox can ever hold, so a file larger than this is not ours.
    static let maxFileBytes = 2_000_000
    private static let schemaVersion = 1

    private struct Stored: Codable {
        let schemaVersion: Int
        let entries: [Lossy]
    }

    /// One entry that may not decode: it is skipped, and the others are kept.
    private struct Lossy: Codable {
        let entry: OutboxEntry?

        init(_ entry: OutboxEntry) {
            self.entry = entry
        }

        init(from decoder: any Decoder) throws {
            entry = try? OutboxEntry(from: decoder)
        }

        func encode(to encoder: any Encoder) throws {
            try entry?.encode(to: encoder)
        }
    }

    private let file: URL

    public init(file: URL) {
        self.file = file
    }

    /// `Application Support/Altune/telemetry-outbox.json`.
    public static func inApplicationSupport(
        fileManager: FileManager = .default
    ) throws(OutboxStoreError) -> FileOutboxStore {
        do {
            let base = try fileManager.url(
                for: .applicationSupportDirectory,
                in: .userDomainMask,
                appropriateFor: nil,
                create: false
            )
            return FileOutboxStore(
                file: base.appendingPathComponent("Altune", isDirectory: true)
                    .appendingPathComponent("telemetry-outbox.json"))
        } catch {
            throw OutboxStoreError(reason: "Application Support is not available")
        }
    }

    public func load() async throws(OutboxStoreError) -> [OutboxEntry] {
        guard FileManager.default.fileExists(atPath: file.path) else { return [] }
        let data: Data
        do {
            data = try Data(contentsOf: file)
        } catch {
            throw OutboxStoreError(reason: "the outbox file could not be read")
        }
        guard data.count <= Self.maxFileBytes else {
            throw OutboxStoreError(reason: "the outbox file is too large to be ours")
        }
        guard let stored = try? JSONDecoder().decode(Stored.self, from: data),
            stored.schemaVersion == Self.schemaVersion
        else {
            throw OutboxStoreError(reason: "the outbox file is not readable")
        }
        return stored.entries.compactMap(\.entry)
    }

    public func save(_ entries: [OutboxEntry]) async throws(OutboxStoreError) {
        do {
            if entries.isEmpty {
                try removeFile()
                return
            }
            try FileManager.default.createDirectory(
                at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
            let data = try JSONEncoder().encode(
                Stored(schemaVersion: Self.schemaVersion, entries: entries.map(Lossy.init)))
            try data.write(to: file, options: Self.writeOptions)
        } catch {
            throw OutboxStoreError(reason: "the outbox file could not be written")
        }
    }

    private func removeFile() throws {
        guard FileManager.default.fileExists(atPath: file.path) else { return }
        try FileManager.default.removeItem(at: file)
    }

    private static var writeOptions: Data.WritingOptions {
        #if os(iOS)
            [.atomic, .completeFileProtectionUntilFirstUserAuthentication]
        #else
            [.atomic]
        #endif
    }
}
