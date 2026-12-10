import Foundation

public enum PinStatus: String, Equatable, Sendable, CaseIterable {
    case queued
    case downloading
    case ready
    case failed
}

/// One pinned track: waiting, downloading, on the device (`ready`, with its file) or given up.
public struct PinnedEntry: Equatable, Sendable {
    public let trackID: String
    public let status: PinStatus
    /// The file name in the pinned folder; set only when `ready`.
    public let file: String?
    /// The server's version of the audio the file holds, when it said one.
    public let version: String?
    public let bytes: Int64

    static func waiting(_ trackID: String, _ status: PinStatus) -> PinnedEntry {
        PinnedEntry(trackID: trackID, status: status, file: nil, version: nil, bytes: 0)
    }

    static func ready(
        _ trackID: String, file: String, version: String?, bytes: Int64
    ) -> PinnedEntry {
        PinnedEntry(
            trackID: trackID, status: .ready, file: file, version: version, bytes: bytes)
    }

    /// A track that needs a download: never pinned, or its last try failed.
    static func needsDownload(_ entry: PinnedEntry?) -> Bool {
        entry == nil || entry?.status == .failed
    }
}

/// What is pinned, and for whom. Kept on disk between launches.
public struct PinIndex: Equatable, Sendable {
    public var owner: String?
    public var entries: [String: PinnedEntry] = [:]

    public init(owner: String?, entries: [String: PinnedEntry] = [:]) {
        self.owner = owner
        self.entries = entries
    }
}

public enum PinIndexCodec {
    public static let schemaVersion = 1

    private struct Wire: Codable {
        var schemaVersion: Int
        var owner: String?
        var entries: [String: WireEntry]
    }

    private struct WireEntry: Codable {
        var status: String
        var file: String?
        var version: String?
        var bytes: Int64?
    }

    /// Reads one entry or none, so one bad entry cannot hide the rest.
    private struct Lossy: Decodable {
        let entry: WireEntry?
        init(from decoder: any Decoder) throws {
            entry = try? WireEntry(from: decoder)
        }
    }

    private struct LossyWire: Decodable {
        var schemaVersion: Int
        var owner: String?
        var entries: [String: Lossy]
    }

    public struct Decoded: Equatable, Sendable {
        public let index: PinIndex
        /// How many entries were left out because they were malformed.
        public let dropped: Int
    }

    /// Nil when the bytes are not an index of this schema; the caller then knows nothing is
    /// known, which is not the same as nothing being pinned.
    public static func decode(_ data: Data) -> Decoded? {
        guard let wire = try? JSONDecoder().decode(LossyWire.self, from: data),
            wire.schemaVersion == schemaVersion
        else { return nil }
        var entries: [String: PinnedEntry] = [:]
        var dropped = 0
        for (id, lossy) in wire.entries {
            if let wireEntry = lossy.entry, let entry = narrow(id, wireEntry) {
                entries[id] = entry
            } else {
                dropped += 1
            }
        }
        return Decoded(index: PinIndex(owner: wire.owner, entries: entries), dropped: dropped)
    }

    public static func encode(_ index: PinIndex) -> Data? {
        let wire = Wire(
            schemaVersion: schemaVersion, owner: index.owner,
            entries: index.entries.mapValues {
                WireEntry(
                    status: $0.status.rawValue, file: $0.file, version: $0.version,
                    bytes: $0.status == .ready ? $0.bytes : nil)
            })
        let encoder = JSONEncoder()
        encoder.outputFormatting = [.sortedKeys]
        return try? encoder.encode(wire)
    }

    private static func narrow(_ id: String, _ wire: WireEntry) -> PinnedEntry? {
        guard PinnedNames.isSafeID(id), let status = PinStatus(rawValue: wire.status) else {
            return nil
        }
        guard status == .ready else { return .waiting(id, status) }
        guard let file = wire.file, PinnedNames.trackID(ofFile: file) == id else { return nil }
        return .ready(id, file: file, version: wire.version, bytes: max(wire.bytes ?? 0, 0))
    }
}
