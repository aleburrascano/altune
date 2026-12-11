import Foundation

struct PinIndexStore: Sendable {
    static let directory = "offline"
    static let fileName = "pinned.json"
    static let maxBytes = 32 * 1_024 * 1_024

    enum Loaded: Equatable {
        case missing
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

    func save(_ index: PinIndex) -> Bool {
        guard let data = PinIndexCodec.encode(index) else { return false }
        return (try? store.write(data, Self.directory, Self.fileName)) != nil
    }

    func remove() -> Bool {
        (try? store.delete(Self.directory, Self.fileName)) != nil
    }
}
