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
    /// A directory or file name that is not one plain path component.
    case invalidName
    /// The file to read or move is not there.
    case missing
    /// The file is larger than the caller allowed to read.
    case tooLarge
    case noSpace
    case ioFailure
}

/// The files the offline module keeps: audio and its index. Two levels only: a directory, and
/// files in it, both named by one plain component (no `/`, `..`, empty or control characters).
/// The module's own root is the store's business; a name can never reach outside it.
///
/// Every call is synchronous and quick. `FileStoreContract` is the suite every store must pass.
public protocol FileStore: Sendable {
    /// The files in a directory; none when it does not exist.
    func list(_ directory: String) throws(FileStoreError) -> [StoredFile]

    /// The file's bytes; nil when it does not exist. Throws `tooLarge` past `maxBytes`.
    func read(_ directory: String, _ name: String, maxBytes: Int) throws(FileStoreError)
        -> Data?

    /// Makes the directory if needed, and replaces the file whole or not at all.
    func write(_ data: Data, _ directory: String, _ name: String) throws(FileStoreError)

    /// Takes the file at `source` (outside the store) as the named file, replacing it. The
    /// source is gone afterwards.
    func adopt(_ source: URL, _ directory: String, _ name: String) throws(FileStoreError)

    /// Renames within a directory, replacing the target. Throws `missing` for no source.
    func rename(_ directory: String, from old: String, to new: String) throws(FileStoreError)

    /// Removes the file. A file that is not there is already removed, so that is not an error.
    func delete(_ directory: String, _ name: String) throws(FileStoreError)

    /// The url of an existing file, to hand to a player; nil when there is no such file.
    func location(_ directory: String, _ name: String) -> URL?

    /// Bytes free on the volume; nil when it cannot be told.
    func freeBytes() -> Int64?
}

public enum FileNames {
    public static let maxBytes = 255

    /// One plain path component.
    public static func isPlain(_ name: String) -> Bool {
        guard !name.isEmpty, name.utf8.count <= maxBytes, name != ".", name != ".." else {
            return false
        }
        return !name.unicodeScalars.contains { $0 == "/" || $0 == "\\" || $0.value < 0x20 }
    }
}
