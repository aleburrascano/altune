import Foundation

public struct StoredFile: Equatable, Sendable {
    public let name: String
    public let size: Int64

    public init(name: String, size: Int64) {
        self.name = name
        self.size = size
    }
}

public enum FileStoreError: Error, Equatable, Sendable {
    case invalidName
    case missing
    case tooLarge
    case noSpace
    case ioFailure
}

public protocol FileStore: Sendable {
    func list(_ directory: String) throws(FileStoreError) -> [StoredFile]

    func read(_ directory: String, _ name: String, maxBytes: Int) throws(FileStoreError)
        -> Data?

    func write(_ data: Data, _ directory: String, _ name: String) throws(FileStoreError)

    func adopt(_ source: URL, _ directory: String, _ name: String) throws(FileStoreError)

    func rename(_ directory: String, from old: String, to new: String) throws(FileStoreError)

    func delete(_ directory: String, _ name: String) throws(FileStoreError)

    func location(_ directory: String, _ name: String) -> URL?

    func freeBytes() -> Int64?
}

public enum FileNames {
    public static let maxBytes = 255

    public static func isPlain(_ name: String) -> Bool {
        guard !name.isEmpty, name.utf8.count <= maxBytes, name != ".", name != ".." else {
            return false
        }
        return !name.unicodeScalars.contains { $0 == "/" || $0 == "\\" || $0.value < 0x20 }
    }
}
