import Foundation

/// The pin index file, with the user it belongs to.
struct PinIndexStore: Sendable {
    static let directory = "offline"
    static let fileName = "pinned.json"
    /// An index is a few hundred bytes a track; anything bigger is not ours.
    static let maxBytes = 32 * 1_024 * 1_024

    enum Loaded: Equatable {
        case missing
        /// A file is there but is not an index of this schema, or could not be read.
        case unreadable
        case found(PinIndex, dropped: Int)
    }

    let store: any FileStore

    func load() -> Loaded {
        let data: Data?
        do {
            data = try store.read(Self.directory, Self.fileName, maxBytes: Self.maxBytes)
        } catch {
            return .unreadable
        }
        guard let data else { return .missing }
        guard let decoded = PinIndexCodec.decode(data) else { return .unreadable }
        return .found(decoded.index, dropped: decoded.dropped)
    }

    /// False when it could not be written; the in-memory state stays right.
    func save(_ index: PinIndex) -> Bool {
        guard let data = PinIndexCodec.encode(index) else { return false }
        return (try? store.write(data, Self.directory, Self.fileName)) != nil
    }

    func remove() -> Bool {
        (try? store.delete(Self.directory, Self.fileName)) != nil
    }
}
